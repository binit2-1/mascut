package pipeline

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Models of whisper.cpp (MIT). Fetched once, when the first recording in a
// language is written down.
var modelSums = map[string]string{
	"base.en": "a03779c86df3323075f5e796cb2ce5029f00ec8869eee3fdfb897afe36c6d002", // 141 MB
	"base":    "60ed5bc3dd14eea856493d334349b405782ddcaf0028d4b5df4088345fba2efe", // 141 MB
	"small":   "1be3a9b2063867b937e64e2ec7483364a79917e157fa98c5d94b5c1fffea987b", // 465 MB
}

var modelURL = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-%s.bin"

// errNoWhisper means that HyperFrames has to install it first (it needs
// Node.js and a C++ compiler for that).
var errNoWhisper = errors.New("whisper.cpp is not installed yet")

// whisper finds the listening program and its model, and fetches the model if
// only that is missing.
func whisper(model string) (bin, weights string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	theirs := filepath.Join(home, ".cache", "hyperframes", "whisper")
	bin = filepath.Join(theirs, "whisper.cpp", "build", "bin", "whisper-cli")
	if !fileExists(bin) {
		if bin, err = exec.LookPath("whisper-cli"); err != nil { // beside Mascut, see proc.Bundled
			return "", "", errNoWhisper
		}
	}
	name := "ggml-" + model + ".bin"
	if weights = filepath.Join(theirs, "models", name); fileExists(weights) {
		return bin, weights, nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", "", err
	}
	if weights = filepath.Join(cache, "mascut", "models", name); fileExists(weights) {
		return bin, weights, nil
	}
	sum, ok := modelSums[model]
	if !ok {
		return "", "", errNoWhisper
	}
	fmt.Fprintln(os.Stderr, "fetching the listening model "+model+" (once)")
	if err := fetchModel(fmt.Sprintf(modelURL, model), weights, sum); err != nil {
		return "", "", fmt.Errorf("could not fetch the listening model (it is needed once, and carries on where it stopped when you try again): %w", err)
	}
	return bin, weights, nil
}

// fetchModel downloads a large file. What arrived before a break is kept.
func fetchModel(url, file, sum string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	part := file + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if busy, _ := proc.TryLock(f); busy {
		return errors.New("another Mascut is fetching it right now")
	}
	h := sha256.New()
	have, err := io.Copy(h, f) // leaves the file at its end
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusPartialContent:
	case http.StatusRequestedRangeNotSatisfiable: // it is all here
		res.Body = http.NoBody
	case http.StatusOK: // from the start
		h.Reset()
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
	default:
		return errors.New(res.Status)
	}
	if _, err := io.Copy(io.MultiWriter(f, h), res.Body); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if err := cmp.Or(f.Sync(), f.Close()); err != nil {
		return err
	}
	if got != sum {
		os.Remove(part)
		return fmt.Errorf("the download is not the expected file (%s)", got)
	}
	return proc.Rename(part, file)
}
