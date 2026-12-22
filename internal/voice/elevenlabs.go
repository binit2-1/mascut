package voice

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var elevenBase = "https://api.elevenlabs.io" // another address in tests

// elevenModel speaks English and Hindi and takes 10,000 characters at once.
const (
	elevenModel = "eleven_multilingual_v2"
	elevenLimit = 9500
)

// elevenVoices lists the voices of the user's account, their own clones too.
func elevenVoices(ctx context.Context, e Engine) ([]Voice, error) {
	k, err := key(e)
	if err != nil {
		return nil, err
	}
	out := []Voice{}
	for q := (url.Values{"page_size": {"100"}}); ; {
		body, err := elevenCall(ctx, k, "GET", "/v2/voices?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		var r struct {
			Voices []struct {
				ID       string            `json:"voice_id"`
				Name     string            `json:"name"`
				Category string            `json:"category"`
				Labels   map[string]string `json:"labels"`
				Preview  string            `json:"preview_url"`
			} `json:"voices"`
			More bool   `json:"has_more"`
			Next string `json:"next_page_token"`
		}
		if err := json.Unmarshal(body, &r); err != nil {
			return nil, fmt.Errorf("ElevenLabs sent a list Mascut cannot read: %w", err)
		}
		for _, v := range r.Voices {
			var about []string
			if v.Category == "cloned" || v.Category == "professional" {
				about = append(about, "cloned")
			}
			for _, l := range []string{"gender", "accent", "use_case"} {
				if s := strings.ReplaceAll(v.Labels[l], "_", " "); s != "" {
					about = append(about, s)
				}
			}
			out = append(out, Voice{ID: v.ID, Name: v.Name, About: strings.Join(about, ", "), Sample: v.Preview})
		}
		if !r.More || r.Next == "" || len(out) >= 500 {
			return out, nil
		}
		q.Set("next_page_token", r.Next)
	}
}

func elevenSpeak(ctx context.Context, e Engine, c Choice, text string) ([]byte, error) {
	k, err := key(e)
	if err != nil {
		return nil, err
	}
	id := cmp.Or(c.Voice, os.Getenv("ELEVENLABS_VOICE_ID"))
	if id == "" {
		return nil, errors.New("choose an ElevenLabs voice first (in the terminal: --voice-id, see `mascut voice --list --engine elevenlabs`)")
	}
	body, _ := json.Marshal(map[string]string{"text": text, "model_id": elevenModel})
	return elevenCall(ctx, k, "POST", "/v1/text-to-speech/"+url.PathEscape(id)+"?output_format=mp3_44100_128", body)
}

func elevenCall(ctx context.Context, k, method, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, elevenBase+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", k)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := web.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ElevenLabs could not be reached: %s", redact(err.Error(), k))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 200 {
		return data, nil
	}
	// detail is an object, a sentence, or a list, depending on the problem.
	var r struct{ Detail json.RawMessage }
	var d struct{ Status, Code, Message string }
	_ = json.Unmarshal(data, &r)
	if json.Unmarshal(r.Detail, &d) != nil {
		_ = json.Unmarshal(r.Detail, &d.Message)
	}
	said := redact(cmp.Or(d.Message, fmt.Sprintf("%.300s", data)), k)
	switch kind := d.Status + " " + d.Code; {
	case strings.Contains(kind, "quota_exceeded"):
		return nil, fmt.Errorf("your ElevenLabs credit is used up: %s", said)
	case strings.Contains(kind, "missing_permissions"):
		return nil, fmt.Errorf("this ElevenLabs key may not do that. Allow Text to Speech and Voices for it on their website: %s", said)
	case resp.StatusCode == 402:
		return nil, fmt.Errorf("your ElevenLabs plan does not include this voice. Choose another one: %s", said)
	case resp.StatusCode == 401:
		return nil, fmt.Errorf("ElevenLabs did not accept the key. Check it in Preferences: %s", said)
	}
	return nil, fmt.Errorf("ElevenLabs refused (HTTP %d): %s", resp.StatusCode, said)
}
