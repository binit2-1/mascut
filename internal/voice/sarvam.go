package voice

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var sarvamBase = "https://api.sarvam.ai" // another address in tests

const (
	sarvamModel = "bulbul:v3"
	sarvamLimit = 2400 // it takes 2,500 characters at once
)

// Sarvam has no request that lists its voices. These are the ones its
// documentation names for bulbul:v3; each speaks every language.
var sarvamSpeakers = strings.Fields(`shubh aditya ritu priya neha rahul pooja rohan simran kavya amit dev ishita
	shreya ratan varun manan sumit roopa kabir aayan ashutosh advait anand tanya tarun sunny mani gokul vijay
	shruti suhani mohit kavitha rehan soham rupali`)

func sarvamVoices() []Voice {
	out := make([]Voice, len(sarvamSpeakers))
	for i, s := range sarvamSpeakers {
		out[i] = Voice{ID: s, Name: strings.ToUpper(s[:1]) + s[1:]}
	}
	return out
}

func sarvamSpeak(ctx context.Context, e Engine, c Choice, text string) ([]byte, error) {
	k, err := key(e)
	if err != nil {
		return nil, err
	}
	lang := "en-IN"
	if c.Language == "hi" {
		lang = "hi-IN"
	}
	body, _ := json.Marshal(map[string]any{"text": text, "language_code": lang, "model": sarvamModel,
		"speaker": cmp.Or(c.Voice, sarvamSpeakers[0]), "speech_sample_rate": 48000, "output_audio_codec": "wav"})
	req, err := http.NewRequestWithContext(ctx, "POST", sarvamBase+"/text-to-speech", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("api-subscription-key", k)
	req.Header.Set("Content-Type", "application/json")
	resp, err := web.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Sarvam could not be reached: %s", redact(err.Error(), k))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		return nil, err
	}
	var r struct {
		Audios []string
		Error  struct{ Message, Code string }
	}
	parsed := json.Unmarshal(data, &r)
	if resp.StatusCode != 200 {
		said := redact(cmp.Or(r.Error.Message, fmt.Sprintf("%.300s", data)), k)
		switch {
		case resp.StatusCode == 402 || r.Error.Code == "insufficient_quota_error":
			return nil, fmt.Errorf("your Sarvam credit is used up: %s", said)
		case resp.StatusCode == 401 || resp.StatusCode == 403:
			return nil, fmt.Errorf("Sarvam did not accept the key. Check it in Preferences: %s", said)
		}
		return nil, fmt.Errorf("Sarvam refused (HTTP %d): %s", resp.StatusCode, said)
	}
	if parsed != nil || len(r.Audios) == 0 {
		return nil, errors.New("Sarvam sent no sound")
	}
	return base64.StdEncoding.DecodeString(r.Audios[0])
}
