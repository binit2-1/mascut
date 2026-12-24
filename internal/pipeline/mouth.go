package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/lipsync"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// MouthFiles is where a project keeps the mouths heard in its narrations, one
// file for each recording. The editor reloads when one appears.
const MouthFiles = "mouth-*.json"

var hearing sync.Map // file > *sync.Once, so a recording is listened to once at a time

// Sounds gives the mouths heard in the narration, or nothing when they cannot
// be had: then the words decide. Without wait it starts listening in the
// background and returns what is known now.
func Sounds(pr *project.Project, pl *plan.Plan, wait bool) []lipsync.Sound {
	if pl.Audio.Narration == "" || os.Getenv("MASCUT_RHUBARB") == "off" {
		return nil
	}
	wav := pr.Abs(pl.Audio.Narration)
	file := mouthFile(pr, wav)
	if file == "" {
		return nil
	}
	if s := readSounds(file); s != nil {
		return s
	}
	once, _ := hearing.LoadOrStore(file, &sync.Once{})
	hear := func() {
		once.(*sync.Once).Do(func() {
			if err := listenTo(pr, pl.Audio, wav, file); err != nil {
				fmt.Fprintf(os.Stderr, "mascut: the mouth is only roughly in time: %v\n", err)
			}
		})
	}
	if !wait {
		go hear()
		return nil
	}
	hear()
	return readSounds(file)
}

var prints sync.Map // path, size and time of a file > what is in it, shortened

func printOf(file string) string {
	st, err := os.Stat(file)
	if err != nil {
		return ""
	}
	at := fmt.Sprint(file, st.Size(), st.ModTime().UnixNano())
	if v, ok := prints.Load(at); ok {
		return v.(string)
	}
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	key := fmt.Sprintf("%x", h.Sum(nil)[:6])
	prints.Store(at, key)
	return key
}

// mouthFile is where the mouths heard in a recording are kept.
func mouthFile(pr *project.Project, wav string) string {
	key := printOf(wav)
	if key == "" {
		return ""
	}
	return pr.Path(".mascut", strings.Replace(MouthFiles, "*", key, 1))
}

func writeSounds(pr *project.Project, wav string, s []lipsync.Sound) {
	file := mouthFile(pr, wav)
	data, err := json.Marshal(s)
	if len(s) == 0 || file == "" || err != nil || os.MkdirAll(filepath.Dir(file), 0o755) != nil {
		return // it is listened to when it is needed
	}
	_ = os.WriteFile(file, data, 0o644)
}

func readSounds(file string) (s []lipsync.Sound) {
	data, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return nil
	}
	return s
}

func listenTo(pr *project.Project, a plan.Audio, wav, file string) error {
	ctx := context.Background()
	if err := lipsync.Fetch(ctx); err != nil {
		return err
	}
	var words []string
	if ws, err := transcript.Load(pr.Abs(a.Transcript)); err == nil {
		for _, w := range ws {
			words = append(words, w.Text)
		}
	}
	s, err := lipsync.Listen(ctx, wav, strings.Join(words, " "), a.Language)
	if err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
