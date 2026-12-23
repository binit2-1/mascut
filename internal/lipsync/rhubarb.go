package lipsync

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Rhubarb Lip Sync (MIT, github.com/DanielSWolf/rhubarb-lip-sync) listens to
// a recording and says which mouth goes with each sound. It runs on this
// computer and is fetched once, when the first video needs a talking figure.
const rhubarbVersion = "1.14.0"

var rhubarbZip = map[string]struct{ name, sum string }{
	"linux":   {"Linux", "a9a9074862cff47b2d59b8bf399a678a3b0b74f9452ad6ad94cb292913dd8667"},
	"darwin":  {"macOS", "f991deacac6c973a14a4431a16a58b842f436531e120cfaea142c87c0d3ab4c5"},
	"windows": {"Windows", "62fa416a8d5e382a3828ee4bef358ce520d0b4cabdeaea75a7ac266d098d1fe3"},
}

// Sound is a stretch of one mouth, named as Rhubarb does: A to H, and X for
// silence.
type Sound struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Value string  `json:"value"`
}

func rhubarbDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "mascut", "rhubarb-"+rhubarbVersion), nil
}

var errOff = errors.New("exact lip movements are switched off (MASCUT_RHUBARB=off)")

// Installed is the path of the program, or "" when it still has to be fetched.
func Installed() string {
	if p := os.Getenv("MASCUT_RHUBARB"); p != "" && p != "off" {
		return p
	}
	dir, err := rhubarbDir()
	if err != nil {
		return ""
	}
	name := "rhubarb"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if st, err := os.Stat(filepath.Join(dir, name)); err == nil && !st.IsDir() {
		return filepath.Join(dir, name)
	}
	return ""
}

// Fetch installs the program when it is missing.
func Fetch(ctx context.Context) error {
	if os.Getenv("MASCUT_RHUBARB") == "off" {
		return errOff
	}
	if Installed() != "" {
		return nil
	}
	pack, ok := rhubarbZip[runtime.GOOS]
	if !ok {
		return fmt.Errorf("exact lip movements are not available on %s", runtime.GOOS)
	}
	dir, err := rhubarbDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".rhubarb-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	url := fmt.Sprintf("https://github.com/DanielSWolf/rhubarb-lip-sync/releases/download/v%s/Rhubarb-Lip-Sync-%[1]s-%s.zip", rhubarbVersion, pack.name)
	file := filepath.Join(tmp, "rhubarb.zip")
	if err := download(ctx, url, file, pack.sum); err != nil {
		return fmt.Errorf("fetch Rhubarb Lip Sync: %w", err)
	}
	out := filepath.Join(tmp, "out")
	if err := unzip(file, out); err != nil {
		return fmt.Errorf("unpack Rhubarb Lip Sync: %w", err)
	}
	if err := os.Rename(out, dir); err != nil && Installed() == "" { // another Mascut may have been faster
		return err
	}
	return nil
}

func download(ctx context.Context, url, file, sum string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New(res.Status)
	}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, 300<<20))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return fmt.Errorf("the download is not the expected file (%s)", got)
	}
	return nil
}

// unzip unpacks the program and its speech model, without the archive's own
// top folder and without the parts for other animation programs.
func unzip(file, dir string) error {
	z, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		_, rel, _ := strings.Cut(path.Clean(f.Name), "/")
		if rel == "" || f.FileInfo().IsDir() || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "extras/") || strings.HasPrefix(rel, "tests/") {
			continue
		}
		to := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(rel, "rhubarb") {
			mode = 0o755
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(w, in)
		if err = errors.Join(err, in.Close(), w.Close()); err != nil {
			return err
		}
	}
	return nil
}

// Listen has Rhubarb work out the mouths of a WAV file. The words help it with
// English; any other language it hears sound by sound.
func Listen(ctx context.Context, wav, words, language string) ([]Sound, error) {
	bin := Installed()
	if bin == "" {
		return nil, errors.New("Rhubarb Lip Sync is not installed")
	}
	args := []string{"--quiet", "--exportFormat", "json", "--extendedShapes", "GHX"}
	if language != "" && language != "en" {
		args = append(args, "--recognizer", "phonetic")
	} else if words != "" {
		f, err := os.CreateTemp("", "mascut-words-*.txt")
		if err != nil {
			return nil, err
		}
		defer os.Remove(f.Name())
		_, err = f.WriteString(words)
		if err = errors.Join(err, f.Close()); err != nil {
			return nil, err
		}
		args = append(args, "--dialogFile", f.Name())
	}
	cmd := proc.CommandContext(ctx, bin, append(args, wav)...)
	var msg strings.Builder
	cmd.Stderr = &msg
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Rhubarb Lip Sync: %w: %.300s", err, msg.String())
	}
	var r struct {
		MouthCues []Sound `json:"mouthCues"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, fmt.Errorf("Rhubarb Lip Sync: %w", err)
	}
	if len(r.MouthCues) == 0 {
		return nil, errors.New("Rhubarb Lip Sync heard nothing")
	}
	return r.MouthCues, nil
}

// pause is the shortest silence that shuts the mouth. A shorter one is the
// stop inside a "t" or "k".
const pause = 0.1

// Mouths turns the sounds into the shapes of a figure. The loudness opens the
// mouth further when the voice is strong, and shuts it in every pause, where
// Rhubarb likes to keep the teeth showing.
func Mouths(sounds []Sound, loud []float64) []Cue {
	quiet := threshold(loud)
	var voiced []float64
	for _, l := range loud {
		if l >= quiet {
			voiced = append(voiced, l)
		}
	}
	strong, soft := math.Inf(1), 0.0
	if len(voiced) > 0 {
		slices.Sort(voiced)
		strong, soft = voiced[len(voiced)*7/10], voiced[len(voiced)*4/10]
	}
	silent := make([]bool, len(loud))
	for i := 0; i < len(loud); {
		j := i
		for j < len(loud) && loud[j] < quiet {
			j++
		}
		if float64(j-i)*Step >= pause-1e-9 {
			for k := i; k < j; k++ {
				silent[k] = true
			}
		}
		i = max(j, i+1)
	}

	type piece struct {
		at, end float64
		shape   int
	}
	var ps []piece
	add := func(at, end float64, shape int) {
		if n := len(ps); n > 0 && ps[n-1].shape == shape {
			ps[n-1].end = end
			return
		}
		ps = append(ps, piece{at, end, shape})
	}
	for _, s := range sounds {
		peak := 0.0
		first, last := int(s.Start/Step), min(len(loud), int(math.Ceil(s.End/Step)))
		for i := first; i < last; i++ {
			peak = max(peak, loud[i])
		}
		shape := shapeOf(s.Value, peak >= strong, len(loud) == 0 || peak >= soft)
		at, shut := s.Start, false
		for i := first; i < last; i++ {
			if silent[i] == shut {
				continue
			}
			t := max(s.Start, float64(i)*Step)
			if t > at {
				add(at, t, pick(shut, shape))
			}
			at, shut = t, silent[i]
		}
		if s.End > at {
			add(at, s.End, pick(shut, shape))
		}
	}

	// Every shape is held for two frames at least. A short one gives way to
	// its neighbours, except lips that meet: those are what people notice.
	out := []Cue{{0, Closed}}
	for _, p := range ps {
		last := &out[len(out)-1]
		at := math.Round(p.at*1000) / 1000
		switch {
		case p.shape == last.S:
		case len(out) > 1 && at-last.T < hold-1e-6:
			if last.S != Closed || p.end-p.at > 2*hold {
				if last.S == Closed { // finish the closed lips first
					out = append(out, Cue{math.Round((last.T+hold)*1000) / 1000, p.shape})
				} else {
					last.S = p.shape
				}
			}
		default:
			out = append(out, Cue{at, p.shape})
		}
	}
	return slices.CompactFunc(out, func(a, b Cue) bool { return a.S == b.S })
}

func pick(shut bool, shape int) int {
	if shut {
		return Closed
	}
	return shape
}

func shapeOf(value string, strong, normal bool) int {
	switch value {
	case "B": // most consonants, and "ee"
		if strong {
			return Teeth
		}
		return Slight
	case "C", "H":
		if strong {
			return Wide
		}
		return Open
	case "D":
		if normal {
			return Wide
		}
		return Open
	case "E":
		return Round
	case "F":
		return Pucker
	case "G":
		return Bite
	}
	return Closed // A: lips together; X: silence
}
