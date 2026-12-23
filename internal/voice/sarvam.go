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
	"mime/multipart"
	"net/http"
	"os"
	"strings"
)

var sarvamBase = "https://api.sarvam.ai" // another address in tests

// sarvamURL is where Sarvam answers. MASCUT_SARVAM_URL names a stand-in for checks.
func sarvamURL() string { return cmp.Or(os.Getenv("MASCUT_SARVAM_URL"), sarvamBase) }

const (
	sarvamModel = "bulbul:v3"
	sarvamLimit = 2400 // it takes 2,500 characters at once
)

// Sarvam lists only cloned voices, not its ready-made ones. These are the ones its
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

// cloned voices of the user have ids like svc-<uuid>, go to another address and
// take shorter texts than the ready-made ones.
const sarvamCloneLimit = 950 // it takes 1,000 characters at once

func sarvamCloned(id string) bool { return strings.HasPrefix(id, "svc-") }

// SarvamOwn lists the voices the user cloned. It costs nothing, so it also
// shows whether the key works.
func SarvamOwn(ctx context.Context) ([]Voice, error) {
	e, err := Lookup("sarvam")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", sarvamURL()+"/voices?limit=200", nil)
	if err != nil {
		return nil, err
	}
	data, err := sarvamDo(req, e)
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			Voices []struct{ ID, Name, Status string }
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("Sarvam's list of voices could not be read: %w", err)
	}
	var out []Voice
	for _, v := range r.Data.Voices {
		if v.Status != "deleted" && sarvamCloned(v.ID) {
			out = append(out, Voice{ID: v.ID, Name: cmp.Or(v.Name, v.ID), About: "your voice"})
		}
	}
	return out, nil
}

// errKey is a key Sarvam does not accept.
var errKey = errors.New("Sarvam did not accept the key. Check it in Preferences")

// sarvamAll puts the user's own voices first. The ready-made ones do not need
// that list, so they stay when only the list is out of order.
func sarvamAll(ctx context.Context) ([]Voice, error) {
	if e, err := Lookup("sarvam"); err != nil || ready(e) != nil {
		return sarvamVoices(), nil
	}
	own, err := SarvamOwn(ctx)
	if errors.Is(err, errKey) {
		return nil, err
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mascut: your own Sarvam voices are missing:", err)
	}
	return append(own, sarvamVoices()...), nil
}

func sarvamSpeak(ctx context.Context, _ Engine, c Choice, text string) ([]byte, error) {
	e, err := Lookup("sarvam")
	if err != nil {
		return nil, err
	}
	lang := "en-IN"
	if c.Language == "hi" {
		lang = "hi-IN"
	}
	var body bytes.Buffer
	path, kind := "/text-to-speech", "application/json"
	if sarvamCloned(c.Voice) {
		form := multipart.NewWriter(&body)
		for _, f := range [][2]string{{"voice_id", c.Voice}, {"text", text}, {"language_code", lang},
			{"speech_sample_rate", "48000"}, {"output_audio_codec", "wav"}} {
			if err := form.WriteField(f[0], f[1]); err != nil {
				return nil, err
			}
		}
		if err := form.Close(); err != nil {
			return nil, err
		}
		path, kind = "/voices/clone", form.FormDataContentType()
	} else if err := json.NewEncoder(&body).Encode(map[string]any{"text": text, "language_code": lang, "model": sarvamModel,
		"speaker": cmp.Or(c.Voice, sarvamSpeakers[0]), "speech_sample_rate": 48000, "output_audio_codec": "wav"}); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", sarvamURL()+path, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", kind)
	data, err := sarvamDo(req, e)
	if err != nil {
		return nil, err
	}
	var r struct {
		Audios []string
		Audio  string `json:"audio_b64"`
	}
	if json.Unmarshal(data, &r) == nil && r.Audio == "" && len(r.Audios) > 0 {
		r.Audio = r.Audios[0]
	}
	if r.Audio == "" {
		return nil, errors.New("Sarvam sent no sound")
	}
	return base64.StdEncoding.DecodeString(r.Audio)
}

// sarvamDo sends a request with the key and explains what went wrong.
func sarvamDo(req *http.Request, e Engine) ([]byte, error) {
	k, err := key(e)
	if err != nil {
		return nil, err
	}
	req.Header.Set("api-subscription-key", k)
	resp, err := web.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Sarvam could not be reached: %s", redact(err.Error(), k))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 200 {
		return data, nil
	}
	var r struct {
		Error struct{ Message, Code string }
	}
	_ = json.Unmarshal(data, &r)
	said := redact(cmp.Or(r.Error.Message, fmt.Sprintf("%.300s", data)), k)
	switch {
	case resp.StatusCode == 402 || r.Error.Code == "insufficient_quota_error":
		return nil, fmt.Errorf("your Sarvam credit is used up: %s", said)
	case resp.StatusCode == 401 || resp.StatusCode == 403:
		return nil, fmt.Errorf("%w: %s", errKey, said)
	}
	return nil, fmt.Errorf("Sarvam refused (HTTP %d): %s", resp.StatusCode, said)
}
