package voice

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/run"
)

// tone is a second of sound, as a service would send it.
func tone(t *testing.T, ext string) []byte {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	f := filepath.Join(t.TempDir(), "tone."+ext)
	if err := run.FFmpeg("-f", "lavfi", "-i", "sine=f=220:d=1", "-ar", "44100", f); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func serve(t *testing.T, base *string, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	was := *base
	*base = srv.URL
	t.Cleanup(func() { srv.Close(); *base = was })
}

func TestSplit(t *testing.T) {
	for _, s := range []string{
		"One. Two! Three? And the rest",
		"यह पहला वाक्य है। यह दूसरा है। और यह तीसरा।",
		strings.Repeat("word ", 40),
		strings.Repeat("क", 50),
	} {
		parts := split(s, 20)
		for _, p := range parts {
			if n := len([]rune(p)); n > 20 || n == 0 {
				t.Errorf("%q has %d characters", p, n)
			}
		}
		squash := func(s string) string { return strings.Join(strings.Fields(s), "") }
		if squash(strings.Join(parts, "")) != squash(s) {
			t.Errorf("words were lost: %q", parts)
		}
	}
	if got := split("One. Two. Three.", 10); len(got) != 2 || got[0] != "One. Two." {
		t.Errorf("should cut at a sentence: %q", got)
	}
}

func TestTempo(t *testing.T) {
	for _, c := range [][3]float64{{30, 30, 1}, {30, 0, 1}, {31.5, 30, 1.05}, {60, 30, 1.08}, {10, 30, 0.92}} {
		if got := tempo(c[0], c[1]); math.Abs(got-c[2]) > 0.001 {
			t.Errorf("tempo(%v, %v) = %v, want %v", c[0], c[1], got, c[2])
		}
	}
}

func TestElevenLabs(t *testing.T) {
	sound := tone(t, "mp3")
	t.Setenv("ELEVENLABS_API_KEY", "sekrit")
	calls := 0
	serve(t, &elevenBase, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "sekrit" {
			t.Error("key not sent")
		}
		if r.URL.Path == "/v2/voices" {
			if r.URL.Query().Get("next_page_token") == "" {
				w.Write([]byte(`{"voices":[{"voice_id":"v1","name":"Ana","category":"premade","labels":{"gender":"female","accent":"british"},"preview_url":"https://x/ana.mp3"}],"has_more":true,"next_page_token":"p2"}`))
			} else {
				w.Write([]byte(`{"voices":[{"voice_id":"v2","name":"Me","category":"cloned"}],"has_more":false}`))
			}
			return
		}
		calls++
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/text-to-speech/v1" || !strings.Contains(string(b), `"text":"Hello"`) {
			t.Errorf("request %s %s", r.URL.Path, b)
		}
		w.Write(sound)
	})
	vs, err := List(context.Background(), "elevenlabs", "en")
	if err != nil || len(vs) != 2 || vs[0].About != "female, british" || vs[0].Sample == "" || vs[1].About != "cloned" {
		t.Fatalf("voices %+v %v", vs, err)
	}
	out := filepath.Join(t.TempDir(), "o.wav")
	if err := Say(context.Background(), Choice{Engine: "elevenlabs", Voice: "v1"}, "Hello", out, 5); err != nil {
		t.Fatal(err)
	}
	if d, _ := run.Duration(out); calls != 1 || d < 1.03 || d > 1.2 {
		t.Fatalf("read %d times, %.2fs long: must read once and only stretch a little", calls, d)
	}
}

func TestElevenLabsErrors(t *testing.T) {
	t.Setenv("ELEVENLABS_API_KEY", "sekrit")
	status, body := 0, ""
	serve(t, &elevenBase, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	})
	for _, c := range []struct {
		status     int
		body, want string
	}{
		{401, `{"detail":{"status":"invalid_api_key","message":"bad key sekrit"}}`, "did not accept the key"},
		{401, `{"detail":{"status":"quota_exceeded","message":"0 left"}}`, "used up"},
		{402, `{"detail":{"code":"paid_plan_required","message":"library voice"}}`, "plan does not include"},
		{422, `{"detail":[{"msg":"odd sekrit"}]}`, "HTTP 422"},
		{500, `oops`, "oops"},
	} {
		status, body = c.status, c.body
		err := Say(context.Background(), Choice{Engine: "elevenlabs", Voice: "v"}, "x", filepath.Join(t.TempDir(), "o.wav"), 0)
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "sekrit") {
			t.Errorf("%d: %v, want %q without the key", c.status, err, c.want)
		}
	}
}

func TestSarvam(t *testing.T) {
	sound := base64.StdEncoding.EncodeToString(tone(t, "wav"))
	t.Setenv("SARVAM_API_KEY", "sekrit")
	calls := 0
	serve(t, &sarvamBase, func(w http.ResponseWriter, r *http.Request) {
		calls++
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		if r.URL.Path != "/text-to-speech" || r.Header.Get("api-subscription-key") != "sekrit" ||
			b["language_code"] != "hi-IN" || b["speaker"] != "ritu" || b["model"] != "bulbul:v3" || len([]rune(b["text"].(string))) > 2500 {
			t.Errorf("request %s %v", r.URL.Path, b)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"audios": []string{sound}})
	})
	out := filepath.Join(t.TempDir(), "o.wav")
	script := strings.Repeat("यह एक वाक्य है। ", 200) // 3,200 characters
	if err := Say(context.Background(), Choice{Engine: "sarvam", Voice: "ritu", Language: "hi"}, script, out, 0); err != nil {
		t.Fatal(err)
	}
	if d, _ := run.Duration(out); calls != 2 || math.Abs(d-2) > 0.05 {
		t.Fatalf("%d parts, %.2fs, want 2 parts joined to 2s", calls, d)
	}
}

func TestSarvamErrors(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "sekrit")
	serve(t, &sarvamBase, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(402)
		w.Write([]byte(`{"error":{"message":"no credits for sekrit","code":"insufficient_quota_error"}}`))
	})
	err := Say(context.Background(), Choice{Engine: "sarvam"}, "x", filepath.Join(t.TempDir(), "o.wav"), 0)
	if err == nil || !strings.Contains(err.Error(), "used up") || strings.Contains(err.Error(), "sekrit") {
		t.Fatalf("got %v", err)
	}
}

func TestSampleIsPaidOnce(t *testing.T) {
	sound := base64.StdEncoding.EncodeToString(tone(t, "wav"))
	t.Setenv("SARVAM_API_KEY", "k")
	calls := 0
	serve(t, &sarvamBase, func(w http.ResponseWriter, r *http.Request) {
		calls++
		_ = json.NewEncoder(w).Encode(map[string]any{"audios": []string{sound}})
	})
	dir := t.TempDir()
	for range 2 {
		if _, err := Sample(context.Background(), Choice{Engine: "sarvam", Voice: "ritu", Language: "en"}, dir); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("asked %d times", calls)
	}
}

func TestPaidNeedsKeyAndShowsCost(t *testing.T) {
	t.Setenv("ELEVENLABS_API_KEY", "")
	if err := Ready(Choice{Engine: "elevenlabs"}); err == nil || !strings.Contains(err.Error(), "ELEVENLABS_API_KEY") {
		t.Fatalf("got %v", err)
	}
	if Cost("sarvam", 600) != "about ₹1.80" || Cost("local", 600) != "" {
		t.Fatalf("cost %q %q", Cost("sarvam", 600), Cost("local", 600))
	}
}

func TestSarvamOwnVoice(t *testing.T) {
	sound := base64.StdEncoding.EncodeToString(tone(t, "wav"))
	t.Setenv("SARVAM_API_KEY", "sekrit")
	read := 0
	serve(t, &sarvamBase, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-subscription-key") != "sekrit" {
			t.Error("no key")
		}
		switch r.URL.Path {
		case "/voices":
			w.Write([]byte(`{"status":"success","data":{"voices":[{"id":"svc-1","name":"Me","status":"active"},{"id":"svc-2","name":"Old","status":"deleted"}],"total":2}}`))
		case "/voices/clone":
			read++
			if r.FormValue("voice_id") != "svc-1" || r.FormValue("language_code") != "hi-IN" || len([]rune(r.FormValue("text"))) > 1000 {
				t.Errorf("form %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"audio_b64": sound, "audio": sound})
		default:
			t.Errorf("asked %s", r.URL.Path)
		}
	})
	vs, err := List(context.Background(), "sarvam", "en")
	if err != nil || vs[0].ID != "svc-1" || vs[0].Name != "Me" || vs[1].ID != sarvamSpeakers[0] {
		t.Fatalf("%v %v", vs, err)
	}
	out := filepath.Join(t.TempDir(), "o.wav")
	if err := Say(context.Background(), Choice{Engine: "sarvam", Voice: "svc-1", Language: "hi"}, strings.Repeat("यह एक वाक्य है। ", 100), out, 0); err != nil {
		t.Fatal(err)
	}
	if read != 2 {
		t.Errorf("1,600 characters go in two parts, not %d", read)
	}
}

func TestSarvamVoicesWithoutTheList(t *testing.T) {
	status := 401
	t.Setenv("SARVAM_API_KEY", "sekrit")
	serve(t, &sarvamBase, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
	if _, err := List(context.Background(), "sarvam", "en"); err == nil || !strings.Contains(err.Error(), "did not accept") {
		t.Errorf("a wrong key is said: %v", err)
	}
	status = 500
	if vs, err := List(context.Background(), "sarvam", "en"); err != nil || len(vs) != len(sarvamSpeakers) {
		t.Errorf("the ready-made voices stay: %v", err)
	}
}
