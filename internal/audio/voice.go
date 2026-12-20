package audio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// Espeak renders text with the free, local espeak-ng voice. It sounds robotic
// and is meant for drafts and tests.
func Espeak(text, out string) error {
	tmp := out + ".espeak.wav"
	cmd := exec.Command("espeak-ng", "-s", "165", "-w", tmp, text)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("espeak-ng: %v: %s (install espeak-ng)", err, b)
	}
	defer os.Remove(tmp)
	return exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", tmp, "-ar", "48000", "-ac", "1", out).Run()
}

// ElevenLabs renders text with the ElevenLabs text-to-speech API. It spends
// the account's credits (roughly one credit per character), so callers must
// confirm with the human first. The key comes from ELEVENLABS_API_KEY.
type ElevenLabs struct {
	VoiceID string
	Model   string // default eleven_multilingual_v2
	BaseURL string // default https://api.elevenlabs.io (overridable for tests)
}

func (e ElevenLabs) Render(text, out string) error {
	key := os.Getenv("ELEVENLABS_API_KEY")
	if key == "" {
		return fmt.Errorf("set ELEVENLABS_API_KEY in your environment or .env (never paste it into chat)")
	}
	if e.VoiceID == "" {
		e.VoiceID = os.Getenv("ELEVENLABS_VOICE_ID")
	}
	if e.VoiceID == "" {
		return fmt.Errorf("pick a voice: --voice-id <id> or ELEVENLABS_VOICE_ID (ids are on your ElevenLabs voices page)")
	}
	if e.Model == "" {
		e.Model = "eleven_multilingual_v2"
	}
	if e.BaseURL == "" {
		e.BaseURL = "https://api.elevenlabs.io"
	}
	body, _ := json.Marshal(map[string]string{"text": text, "model_id": e.Model})
	req, err := http.NewRequest("POST", e.BaseURL+"/v1/text-to-speech/"+e.VoiceID+"?output_format=mp3_44100_128", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("xi-api-key", key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/mpeg")
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("ElevenLabs HTTP %d: %s", resp.StatusCode, bytes.ReplaceAll(msg, []byte(key), []byte("***")))
	}
	mp3 := out + ".mp3"
	f, err := os.Create(mp3)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	f.Close()
	defer os.Remove(mp3)
	return exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", mp3, "-ar", "48000", "-ac", "1", out).Run()
}
