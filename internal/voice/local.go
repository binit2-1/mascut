package voice

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// The first of each language is the usual one.
var kokoro = map[string][]Voice{
	"en": {
		{ID: "am_michael", Name: "Michael", About: "male, American"},
		{ID: "am_adam", Name: "Adam", About: "male, American"},
		{ID: "af_heart", Name: "Heart", About: "female, American"},
		{ID: "af_nova", Name: "Nova", About: "female, American"},
		{ID: "af_sky", Name: "Sky", About: "female, American"},
		{ID: "bm_george", Name: "George", About: "male, British"},
		{ID: "bf_emma", Name: "Emma", About: "female, British"},
		{ID: "bf_isabella", Name: "Isabella", About: "female, British"},
	},
	"hi": {
		{ID: "hm_omega", Name: "Omega", About: "male"},
		{ID: "hm_psi", Name: "Psi", About: "male"},
		{ID: "hf_alpha", Name: "Alpha", About: "female"},
		{ID: "hf_beta", Name: "Beta", About: "female"},
	},
}

func localVoices(language string) []Voice {
	if vs, ok := kokoro[language]; ok {
		return vs
	}
	return kokoro["en"]
}

func python() string {
	if p := os.Getenv("HYPERFRAMES_PYTHON"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	venv := filepath.Join(home, ".local", "share", "mascut", "voice")
	if runtime.GOOS == "windows" {
		return filepath.Join(venv, "Scripts", "python.exe")
	}
	return filepath.Join(venv, "bin", "python")
}

func localReady() error {
	p := python()
	if proc.Command(p, "-c", "import importlib.util as u,sys;sys.exit(not(u.find_spec('kokoro_onnx') and u.find_spec('soundfile')))").Run() == nil {
		return nil
	}
	dir := filepath.Dir(filepath.Dir(p))
	return fmt.Errorf("the free voice is not set up yet. Run this once in a terminal, or use your own recording:\nuv venv %s && uv pip install --python %s kokoro-onnx soundfile", dir, p)
}

// sayLocal reads with Kokoro. When the length is off it reads once more, a
// little faster or slower.
func sayLocal(ctx context.Context, c Choice, script, out, work string, seconds float64) error {
	text := filepath.Join(work, "script.txt")
	if err := os.WriteFile(text, []byte(script), 0o600); err != nil {
		return err
	}
	id := c.Voice
	if id == "" {
		id = localVoices(c.Language)[0].ID
	}
	raw := filepath.Join(work, "voice.wav")
	speed := 1.15
	for range 2 {
		args := []string{"-y", "hyperframes@" + run.HyperframesVersion, "tts", "--text-file", text, "--voice", id,
			"--speed", fmt.Sprintf("%.2f", speed), "--output", raw}
		if c.Language == "hi" {
			args = append(args, "--lang", "hi")
		}
		ctx, stop := context.WithTimeout(ctx, 10*time.Minute) // the first time it downloads the voice
		cmd := proc.CommandContext(ctx, "npx", args...)
		cmd.Env = append(os.Environ(), "HYPERFRAMES_PYTHON="+python(), "HYPERFRAMES_NO_TELEMETRY=1", "DO_NOT_TRACK=1")
		cmd.WaitDelay = 3 * time.Second
		msg, err := cmd.CombinedOutput()
		stop()
		if err != nil {
			lines := strings.Split(strings.TrimSpace(string(msg)), "\n")
			return fmt.Errorf("reading the script aloud: %v: %s", err, lines[len(lines)-1])
		}
		if seconds <= 0 {
			break
		}
		got, err := run.Duration(raw)
		if err != nil {
			return err
		}
		next := max(0.95, min(1.3, speed*got/seconds))
		if math.Abs(got-seconds) < seconds*0.08 || math.Abs(next-speed) < 0.03 {
			break
		}
		speed = next
	}
	return join([]string{raw}, out, 1)
}

// sayEspeak uses espeak-ng: instant, robotic, only for testing the timing.
func sayEspeak(ctx context.Context, c Choice, script, out, work string) error {
	lang := "en-us"
	if c.Language == "hi" {
		lang = "hi"
	}
	raw := filepath.Join(work, "voice.wav")
	cmd := proc.CommandContext(ctx, "espeak-ng", "-v", lang, "-s", "165", "-w", raw, "--stdin")
	cmd.Stdin = strings.NewReader(script)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("espeak-ng: %v: %s (install espeak-ng)", err, b)
	}
	return join([]string{raw}, out, 1)
}
