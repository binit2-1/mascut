package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// dtwLate is how far behind the start of a word whisper's DTW times sit,
// measured against recordings with known word times.
const dtwLate = 0.14

type dtwFile struct {
	Transcription []struct {
		Tokens []struct {
			Text string  `json:"text"`
			DTW  float64 `json:"t_dtw"` // hundredths of a second, -1 when unknown
		} `json:"tokens"`
	} `json:"transcription"`
}

// transcribeExact writes the words of narr with times from whisper's DTW mode.
// Its usual times drift by up to half a second, which shows as text that comes
// before the voice. It needs the whisper.cpp HyperFrames installs on first use.
func transcribeExact(narr, out, model, language string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	base := filepath.Join(home, ".cache", "hyperframes", "whisper")
	bin := filepath.Join(base, "whisper.cpp", "build", "bin", "whisper-cli")
	weights := filepath.Join(base, "models", "ggml-"+model+".bin")
	for _, f := range []string{bin, weights} {
		if !fileExists(f) {
			return errors.New("whisper.cpp is not installed yet")
		}
	}
	tmp, err := os.MkdirTemp("", "mascut-words-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	wav, res := filepath.Join(tmp, "voice.wav"), filepath.Join(tmp, "words")
	if err := run.FFmpeg("-i", narr, "-ar", "16000", "-ac", "1", wav); err != nil {
		return err
	}
	msg, err := exec.Command(bin, "-m", weights, "-f", wav, "-l", language, "--dtw", model, "-nfa", "-ojf", "-of", res, "-np").CombinedOutput()
	if err != nil {
		return fmt.Errorf("whisper: %v: %.300s", err, msg)
	}
	data, err := os.ReadFile(res + ".json")
	if err != nil {
		return err
	}
	var f dtwFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	words, err := dtwWords(f)
	if err != nil {
		return err
	}
	data, err = json.MarshalIndent(words, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

func dtwWords(f dtwFile) ([]transcript.Word, error) {
	var ws []transcript.Word
	for _, s := range f.Transcription {
		for _, t := range s.Tokens {
			if strings.HasPrefix(t.Text, "[_") || t.Text == "" {
				continue
			}
			if !strings.HasPrefix(t.Text, " ") && len(ws) > 0 {
				ws[len(ws)-1].Text += t.Text
				continue
			}
			if t.DTW < 0 {
				return nil, errors.New("whisper gave no word times")
			}
			at := math.Max(0, t.DTW/100-dtwLate)
			if n := len(ws); n > 0 {
				at = math.Max(at, ws[n-1].Start+0.02)
			}
			ws = append(ws, transcript.Word{Text: t.Text, Start: at})
		}
	}
	kept := ws[:0]
	for _, w := range ws {
		if w.Text = strings.Trim(strings.TrimSpace(w.Text), `"“”`); transcript.Norm(w.Text) != "" {
			kept = append(kept, w)
		}
	}
	if len(kept) == 0 {
		return nil, errors.New("no words were heard")
	}
	for i := range kept {
		w := &kept[i]
		// A word lasts until the next one, unless there is a pause.
		w.End = w.Start + 0.25 + 0.07*float64(utf8.RuneCountInString(w.Text))
		if i+1 < len(kept) {
			w.End = math.Min(w.End, kept[i+1].Start)
		}
		w.Start, w.End = math.Round(w.Start*1000)/1000, math.Round(w.End*1000)/1000
	}
	return kept, nil
}
