package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func server(t *testing.T, code int, body string) *int {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("MASCUT_NO_UPDATE_CHECK", "")
	asked := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
	old := source
	source = s.URL
	t.Cleanup(func() { s.Close(); source = old })
	return &asked
}

const answer = `{"tag_name":"v0.10.0","body":"Hello\r\n\r\n## New\r\n- **Your own media.** Text\r\n- **Any agent:** Text\r\n- plain\r\n\r\n## Fixed\r\n- **Not this**"}`

func TestNewer(t *testing.T) {
	asked := server(t, 200, answer)
	ctx := context.Background()
	r := Newer(ctx, "0.9.1")
	if r == nil || r.Version != "0.10.0" || r.URL != Page+"/tag/v0.10.0" || !slices.Equal(r.News, []string{"Your own media", "Any agent"}) {
		t.Fatalf("got %+v", r)
	}
	if Newer(ctx, "0.10.0") != nil || Newer(ctx, "1.0.0") != nil || Newer(ctx, "dev") != nil {
		t.Error("told about a version that is not newer")
	}
	if *asked != 1 {
		t.Errorf("asked %d times in a day, want 1", *asked)
	}
	if err := Skip("0.10.0"); err != nil || Newer(ctx, "0.9.1") != nil {
		t.Error("a skipped version came back")
	}
	_ = Skip("")
	if err := Turn(false); err != nil || Newer(ctx, "0.9.1") != nil {
		t.Error("switched off, and still told")
	}
	_ = Turn(true)
	s := Load()
	s.Checked = time.Now().Add(-25 * time.Hour)
	_ = s.save()
	if Newer(ctx, "0.9.1") == nil || *asked != 2 {
		t.Errorf("not asked again the next day (%d)", *asked)
	}
}

func TestNoAnswerIsQuiet(t *testing.T) {
	for _, c := range []struct {
		code int
		body string
	}{{500, ""}, {403, "{}"}, {200, "not json"}, {200, `{"tag_name":"nightly"}`}} {
		asked := server(t, c.code, c.body)
		if r := Newer(context.Background(), "0.1.0"); r != nil {
			t.Errorf("%v: got %+v", c, r)
		}
		if Newer(context.Background(), "0.1.0"); *asked != 1 {
			t.Errorf("%v: asked %d times, a failure also counts for a day", c, *asked)
		}
	}
}
