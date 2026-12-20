package hyperframes

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
)

var update = flag.Bool("update", false, "rewrite golden files")

func samplePlan() *plan.Plan {
	p := plan.New("Golden <Test>", "vertical")
	p.Audio.Narration = "audio/narration.wav"
	p.Beats = []plan.Beat{
		{ID: "hook", Text: "Rust is fast.", Start: 0, End: 1.5, Visual: plan.Visual{Type: "title", Text: "Rust & you", Subtitle: "in 60s"}},
		{ID: "kw", Text: "No GC.", Start: 1.5, End: 3, Visual: plan.Visual{Type: "keyword", Text: "No GC", Emoji: "🦀"},
			Overlays: []plan.Overlay{{Type: "label", Text: "wow", At: 0.5}}},
		{ID: "code", Text: "Look.", Start: 3, End: 5, Visual: plan.Visual{Type: "code", Lang: "rust",
			Code: "let s = \"hi\"; // owner\nlet t = s;", Highlight: []int{2}}},
		{ID: "end", Text: "Bye.", Start: 5, End: 6, Visual: plan.Visual{Type: "emoji", Emoji: "👋", Text: "bye"}},
	}
	return p
}

func sampleInput(t *testing.T) Input {
	th, err := theme.Load("catppuccin-mocha")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := theme.LoadCaption("pop")
	if err != nil {
		t.Fatal(err)
	}
	words := []transcript.Word{{Text: "Rust", Start: 0.1, End: 0.4}, {Text: "is", Start: 0.4, End: 0.6},
		{Text: "fast.", Start: 0.6, End: 1}, {Text: "No", Start: 1.6, End: 1.9}, {Text: "GC.", Start: 1.9, End: 2.4}}
	return Input{Plan: samplePlan(), ProjectDir: "/proj", Words: words, Theme: th, Caption: cs}
}

// TestGolden compares the generated text files with testdata/golden.
// Run `go test ./internal/compile/hyperframes -update` after intended changes.
func TestGolden(t *testing.T) {
	out, err := Compile(sampleInput(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("testdata", "golden")
	var names []string
	for name := range out.Files {
		if strings.HasSuffix(name, ".html") || strings.HasSuffix(name, ".json") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, name)
		if *update {
			os.MkdirAll(filepath.Dir(path), 0o755)
			if err := os.WriteFile(path, out.Files[name], 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run with -update to create)", name, err)
		}
		if !bytes.Equal(want, out.Files[name]) {
			t.Errorf("%s differs from golden (run with -update if intended)", name)
		}
	}
	if out.Copies["assets/narration.wav"] != "/proj/audio/narration.wav" {
		t.Errorf("narration not copied: %v", out.Copies)
	}
	for _, f := range []string{"assets/gsap.min.js", "assets/fonts/Geist-Variable.woff2", "assets/fonts/GeistMono-Variable.woff2"} {
		if len(out.Files[f]) == 0 {
			t.Errorf("missing vendored file %s", f)
		}
	}
}

func TestDeterministicAndEscaped(t *testing.T) {
	a, _ := Compile(sampleInput(t))
	b, _ := Compile(sampleInput(t))
	for k := range a.Files {
		if !bytes.Equal(a.Files[k], b.Files[k]) {
			t.Fatalf("%s is not deterministic", k)
		}
	}
	idx := string(a.Files["index.html"])
	if !strings.Contains(idx, "Golden &lt;Test&gt;") || strings.Contains(idx, "<Test>") {
		t.Error("title must be HTML-escaped")
	}
	if strings.Contains(idx, "cdn.") || strings.Contains(idx, "https://") {
		t.Error("index.html must not hotlink remote resources")
	}
}

func TestCustomFont(t *testing.T) {
	in := sampleInput(t)
	in.Plan.Fonts.Display = &plan.Font{Family: "Inter", File: "fonts/Inter.woff2"}
	out, err := Compile(in)
	if err != nil {
		t.Fatal(err)
	}
	idx := string(out.Files["index.html"])
	if !strings.Contains(idx, `--font-display: "Inter", sans-serif;`) || out.Copies["assets/fonts/Inter.woff2"] != "/proj/fonts/Inter.woff2" {
		t.Fatalf("custom display font not wired up")
	}
	if !strings.Contains(idx, `--font-body: "Geist", sans-serif;`) {
		t.Fatal("body should fall back to Geist")
	}
}

func TestUnknownVisualFails(t *testing.T) {
	in := sampleInput(t)
	in.Plan.Beats[1].Visual.Type = "hologram"
	if _, err := Compile(in); err == nil || !strings.Contains(err.Error(), "hologram") {
		t.Fatalf("want unknown visual error, got %v", err)
	}
}

func TestHighlight(t *testing.T) {
	got := highlight(`let x = "a<b"; // hi`)
	want := `<span class="tok-k">let</span> x = <span class="tok-s">&#34;a&lt;b&#34;</span>; <span class="tok-c">// hi</span>`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}
