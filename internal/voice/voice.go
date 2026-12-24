// Package voice reads a script aloud. Two services are free and run on this
// computer (Kokoro, and espeak for quick timing tests); ElevenLabs and Sarvam
// are paid and called through their official APIs with the user's own key.
package voice

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/run"
)

// Choice is a voice picked by the user.
type Choice struct {
	Engine   string `json:"engine"`         // local | elevenlabs | sarvam | espeak
	Voice    string `json:"voice"`          // the service's own id; empty takes the usual one
	Name     string `json:"name,omitempty"` // for showing it
	Language string `json:"language"`       // en | hi
}

// Voice is one voice a service offers.
type Voice struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	About  string `json:"about,omitempty"`  // "male, British, narration"
	Sample string `json:"sample,omitempty"` // address of a free sample, when the service has one
}

// Engine is a service that can read a script.
type Engine struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	EnvKey    string   `json:"envKey,omitempty"` // empty: free, on this computer
	Languages []string `json:"languages"`
	Currency  string   `json:"currency,omitempty"`
	Price     float64  `json:"price,omitempty"`   // about, for 1,000 characters
	Problem   string   `json:"problem,omitempty"` // why it cannot be used now
}

// Paid reports whether using it spends the user's credit.
func (e Engine) Paid() bool { return e.EnvKey != "" }

// The prices are the services' list prices of 2026-12-22, without tax.
var engines = []Engine{
	{ID: "local", Name: "This computer", Languages: []string{"en", "hi"}},
	{ID: "elevenlabs", Name: "ElevenLabs", EnvKey: "ELEVENLABS_API_KEY", Languages: []string{"en", "hi"}, Currency: "$", Price: 0.08},
	{ID: "sarvam", Name: "Sarvam", EnvKey: "SARVAM_API_KEY", Languages: []string{"en", "hi"}, Currency: "₹", Price: 3},
	{ID: "espeak", Name: "Robot (timing test)", Languages: []string{"en", "hi"}},
}

// Engines lists the services, each with what is missing before it works.
func Engines() []Engine {
	out := make([]Engine, len(engines))
	copy(out, engines)
	for i := range out {
		if err := ready(out[i]); err != nil {
			out[i].Problem = err.Error()
		}
	}
	return out
}

// Lookup finds a service; an empty id is the free voice.
func Lookup(id string) (Engine, error) {
	if id == "" {
		id = "local"
	}
	for _, e := range engines {
		if e.ID == id {
			return e, nil
		}
	}
	return Engine{}, fmt.Errorf("unknown voice service %q (local, elevenlabs, sarvam, espeak)", id)
}

// Ready reports what is missing before a choice can be used.
func Ready(c Choice) error {
	e, err := Lookup(c.Engine)
	if err != nil {
		return err
	}
	return ready(e)
}

func ready(e Engine) error {
	if e.Paid() {
		_, err := key(e)
		return err
	}
	if e.ID == "local" {
		return localReady()
	}
	return nil
}

func key(e Engine) (string, error) {
	if k := os.Getenv(e.EnvKey); k != "" {
		return k, nil
	}
	return "", fmt.Errorf("%s needs a key. Add it in Preferences, or set %s in your environment or .env (never paste it into chat)", e.Name, e.EnvKey)
}

// Cost is about what reading n characters costs, for example "about ₹1.80";
// empty when it is free.
func Cost(engine string, n int) string {
	e, err := Lookup(engine)
	if err != nil || !e.Paid() {
		return ""
	}
	return fmt.Sprintf("about %s%.2f", e.Currency, math.Max(0.01, e.Price*float64(n)/1000))
}

// List returns the voices of a service for a language.
func List(ctx context.Context, engine, language string) ([]Voice, error) {
	e, err := Lookup(engine)
	if err != nil {
		return nil, err
	}
	switch e.ID {
	case "elevenlabs":
		return elevenVoices(ctx, e)
	case "sarvam":
		return sarvamAll(ctx)
	case "espeak":
		return []Voice{{ID: "espeak", Name: "Robot"}}, nil
	}
	return localVoices(language), nil
}

// Say reads script into out, a 48 kHz mono WAV. seconds is how long it should
// take; 0 leaves the voice at its own pace. A paid service reads only once.
func Say(ctx context.Context, c Choice, script, out string, seconds float64) error {
	e, err := Lookup(c.Engine)
	if err != nil {
		return err
	}
	if err := ready(e); err != nil {
		return err
	}
	if script = strings.TrimSpace(script); script == "" {
		return errors.New("write the narration script first")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "mascut-say-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	switch e.ID {
	case "local":
		return sayLocal(ctx, c, script, out, work, seconds)
	case "espeak":
		return sayEspeak(ctx, c, script, out, work)
	}
	limit, speak := elevenLimit, elevenSpeak
	if e.ID == "sarvam" {
		limit, speak = sarvamLimit, sarvamSpeak
		if sarvamCloned(c.Voice) {
			limit = sarvamCloneLimit
		}
	}
	var parts, paid []string
	for i, text := range split(script, limit) {
		// What was paid for is kept until the whole script is read, so that a
		// lost connection in a long one does not cost it twice.
		kept := paidFile(e, c, text)
		sound, err := os.ReadFile(kept)
		if err != nil || len(sound) == 0 {
			if sound, err = speak(ctx, e, c, text); err != nil {
				return err
			}
			if os.MkdirAll(filepath.Dir(kept), 0o700) == nil {
				_ = os.WriteFile(kept, sound, 0o600)
			}
		}
		paid = append(paid, kept)
		part := filepath.Join(work, fmt.Sprintf("part-%d", i))
		if err := os.WriteFile(part, sound, 0o600); err != nil {
			return err
		}
		parts = append(parts, part)
	}
	joined := filepath.Join(work, "joined.wav")
	if err := join(parts, joined, 1); err != nil {
		return err
	}
	got, err := run.Duration(joined)
	if err != nil {
		return err
	}
	if err := join([]string{joined}, out, tempo(got, seconds)); err != nil {
		return err
	}
	for _, f := range paid {
		_ = os.Remove(f)
	}
	return nil
}

func paidFile(e Engine, c Choice, text string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	data, _ := json.Marshal(c)
	sum := sha256.Sum256(append(append([]byte(e.ID), data...), text...))
	return filepath.Join(dir, "mascut", "spoken", fmt.Sprintf("%x", sum[:12]))
}

// maxStretch is how much a paid reading is sped up or slowed down to fit. More
// is audible, and reading again would cost again.
const maxStretch = 0.08

func tempo(got, want float64) float64 {
	if want <= 0 || got <= 0 {
		return 1
	}
	t := max(1-maxStretch, min(1+maxStretch, got/want))
	if math.Abs(t-1) < 0.02 {
		return 1
	}
	return t
}

// join puts recordings after each other, at the given speed.
func join(parts []string, out string, speed float64) error {
	var args []string
	var chain strings.Builder
	for i, p := range parts {
		args = append(args, "-i", p)
		fmt.Fprintf(&chain, "[%d:a]aresample=48000,aformat=sample_fmts=s16:channel_layouts=mono[a%d];", i, i)
	}
	for i := range parts {
		fmt.Fprintf(&chain, "[a%d]", i)
	}
	fmt.Fprintf(&chain, "concat=n=%d:v=0:a=1", len(parts))
	if speed != 1 {
		fmt.Fprintf(&chain, ",atempo=%.4f", speed)
	}
	chain.WriteString("[o]")
	return run.FFmpeg(append(args, "-filter_complex", chain.String(), "-map", "[o]", "-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le", out)...)
}

var sentence = regexp.MustCompile(`[^.!?।\n]+[.!?।\n]*\s*`)

// split cuts a script into parts of at most limit characters, at the end of a
// sentence where it can.
func split(script string, limit int) []string {
	var out []string
	cur := ""
	add := func(s string) {
		if n := len([]rune(cur)); n > 0 && n+len([]rune(s)) > limit {
			out, cur = append(out, strings.TrimSpace(cur)), ""
		}
		cur += s
	}
	for _, s := range sentence.FindAllString(script, -1) {
		if len([]rune(s)) <= limit {
			add(s)
			continue
		}
		for _, w := range strings.SplitAfter(s, " ") { // one endless sentence
			for r := []rune(w); len(r) > limit; r = []rune(w) {
				add(string(r[:limit]))
				w = string(r[limit:])
			}
			add(w)
		}
	}
	if cur = strings.TrimSpace(cur); cur != "" {
		out = append(out, cur)
	}
	return out
}

var sampleLine = map[string]string{
	"en": "This is how your next video could sound.",
	"hi": "आपका अगला वीडियो कुछ ऐसा सुनाई देगा।",
}

// Sample makes a short recording of a voice in dir and keeps it, so that a
// paid voice is paid for once. It returns the file.
func Sample(ctx context.Context, c Choice, dir string) (string, error) {
	line, ok := sampleLine[c.Language]
	if !ok {
		line = sampleLine["en"]
	}
	sum := sha256.Sum256([]byte(c.Engine + "\x00" + c.Voice + "\x00" + line))
	file := filepath.Join(dir, fmt.Sprintf("%x.wav", sum[:12]))
	if _, err := os.Stat(file); err == nil {
		return file, nil
	}
	tmp := filepath.Join(dir, fmt.Sprintf("%x.part.wav", sum[:12]))
	defer os.Remove(tmp)
	if err := Say(ctx, c, line, tmp, 0); err != nil {
		return "", err
	}
	return file, os.Rename(tmp, file)
}

var web = &http.Client{Timeout: 5 * time.Minute}

func redact(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "***")
}
