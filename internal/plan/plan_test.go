package plan

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestSplitSentences(t *testing.T) {
	got := SplitSentences("Rust is fast. Is it safe?  Yes!\n\nNew   beat here")
	want := []string{"Rust is fast.", "Is it safe?", "Yes!", "New beat here"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHeadline(t *testing.T) {
	cases := map[string]string{
		"Every value has exactly one owner.": "VALUE EXACTLY ONE",
		"The answer is the borrow checker.":  "ANSWER BORROW CHECKER",
		"It is.":                             "",
	}
	for in, want := range cases {
		if got := Headline(in); got != want {
			t.Errorf("Headline(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFromScriptAndRoundTrip(t *testing.T) {
	p := FromScript("Rust", "vertical", "One. Two words here.")
	if len(p.Beats) != 2 || p.Beats[0].Visual.Type != "title" || p.Beats[1].Visual.Type != "keyword" {
		t.Fatalf("unexpected beats: %+v", p.Beats)
	}
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	back, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p, back) {
		t.Fatalf("round trip changed the plan:\n%+v\n%+v", p, back)
	}
}

func TestSecondsUsed(t *testing.T) {
	p := &Plan{Beats: []Beat{
		{Start: 0, End: 3, Visual: Visual{Type: "clip", Asset: "a", Trim: []float64{1, 2}}},
		{Start: 3, End: 5, Visual: Visual{Type: "image", Asset: "a"}},
	}}
	if got := p.SecondsUsed()["a"]; got != 3 {
		t.Fatalf("seconds used = %v, want 3 (1s trimmed clip + 2s image)", got)
	}
}

func TestSplitHindiSentences(t *testing.T) {
	if got := SplitSentences("यह पहला है। यह दूसरा है।"); len(got) != 2 {
		t.Fatalf("got %q", got)
	}
}
