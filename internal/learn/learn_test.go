package learn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
)

func draft() *plan.Plan {
	p := plan.New("t", "vertical")
	p.Beats = []plan.Beat{
		{ID: "hook", Text: "Rust promises memory safety without any garbage collector at all.", Visual: plan.Visual{Type: "title", Text: "Rust"}},
		{ID: "kw", Text: "It is fast.", Visual: plan.Visual{Type: "keyword", Text: "BLAZINGLY FAST AND SAFE", Emoji: "🔥"}},
		{ID: "code", Text: "Look.", Visual: plan.Visual{Type: "code", Code: "a\nb\nc\nd"}},
		{ID: "filler", Text: "Let us get started.", Visual: plan.Visual{Type: "keyword", Text: "START"}},
	}
	return p
}

func final() *plan.Plan {
	p := draft()
	p.Theme = "nord"
	p.Beats = append([]plan.Beat{}, p.Beats[:3]...)
	p.Beats[0].Text = "Rust: memory safety, no garbage collector."
	p.Beats[0].Visual = plan.Visual{Type: "keyword", Text: "NO GC?"}
	p.Beats[1].Visual.Text = "FAST"
	p.Beats[1].Overlays = []plan.Overlay{{Type: "label", Text: "lol"}}
	p.Beats[2].Visual.Code = "a\nb"
	p.Beats = append(p.Beats, plan.Beat{ID: "meme", Text: "Fine.", Visual: plan.Visual{Type: "emoji", Emoji: "🔥"}})
	return p
}

func keys(ls []Lesson) map[string]Lesson {
	m := map[string]Lesson{}
	for _, l := range ls {
		m[l.Key] = l
	}
	return m
}

func TestDiffAndPropose(t *testing.T) {
	changes := Diff(draft(), final())
	kinds := map[string]bool{}
	for _, c := range changes {
		kinds[c.Kind] = true
	}
	for _, k := range []string{ThemeChanged, BeatRemoved, BeatAdded, TextChanged, VisualType, VisualText, CodeChanged, OverlayAdded} {
		if !kinds[k] {
			t.Errorf("missing change %s in %v", k, changes)
		}
	}
	ls := keys(Propose(changes))
	want := map[string]string{
		"hook-visual:keyword": "Open the hook with a `keyword` visual (not `title`).",
		"keyword-words":       "Keep keyword cards shorter: at most 1 word.",
		"code-lines":          "Keep code snippets short: at most 2 lines.",
		"narration:shorter":   "Write shorter, punchier narration sentences.",
		"cut-filler":          "Cut filler: drop beats that do not add a new idea.",
		"add-beat:emoji":      "Use more `emoji` beats; the human added some.",
		"overlays:more":       "Add a label or emoji overlay on punchlines and asides.",
		"default-theme:nord":  "Use the `nord` theme by default.",
	}
	for k, text := range want {
		if l, ok := ls[k]; !ok || l.Text != text {
			t.Errorf("lesson %s = %q, want %q", k, l.Text, text)
		}
	}
	if len(ls["cut-filler"].Evidence) != 1 || !strings.Contains(ls["cut-filler"].Evidence[0], "Let us get started") {
		t.Errorf("evidence should quote the removed beat: %v", ls["cut-filler"].Evidence)
	}
}

func TestNoChangesNoLessons(t *testing.T) {
	if ls := Propose(Diff(draft(), draft())); len(ls) != 0 {
		t.Fatalf("got %v", ls)
	}
}

func TestApplyCountsRepeatsAndPromotes(t *testing.T) {
	md := "# Lessons\n\n" + Marker + "\n"
	l := Lesson{Key: "overlays:more", Text: "Add overlays."}
	if h := HunkFor(md, l); h.Old != "" || h.New != "- Add overlays. <!-- key=overlays:more seen=1 -->" {
		t.Fatalf("hunk %+v", h)
	}
	for range 3 {
		md = Apply(md, l)
	}
	md = Apply(md, Lesson{Key: "other", Text: "Other."})
	es := Parse(md)
	if len(es) != 2 || es[0].Seen != 3 || es[1].Key != "other" {
		t.Fatalf("parsed %+v from\n%s", es, md)
	}
	skillMD := "# Skill\n\n## Hard rules\n- x\n"
	pr := Promotable(md, skillMD)
	if len(pr) != 1 || pr[0].Key != "overlays:more" {
		t.Fatalf("promotable %+v", pr)
	}
	skillMD = Promote(skillMD, pr[0])
	if !strings.Contains(skillMD, LearnedHeading+"\n\n- Add overlays. <!-- key=overlays:more -->") {
		t.Fatalf("promote:\n%s", skillMD)
	}
	if len(Promotable(md, skillMD)) != 0 {
		t.Fatal("already promoted lesson proposed again")
	}
	// A second promotion lands in the same section.
	md2 := Apply(Apply(Apply(md, Lesson{Key: "b", Text: "B."}), Lesson{Key: "b", Text: "B."}), Lesson{Key: "b", Text: "B."})
	skillMD = Promote(skillMD, Promotable(md2, skillMD)[0])
	if strings.Count(skillMD, LearnedHeading) != 1 || !strings.Contains(skillMD, "overlays:more -->\n- B.") {
		t.Fatalf("second promote:\n%s", skillMD)
	}
}

func TestSessionWritesOnlyApproved(t *testing.T) {
	ws := t.TempDir()
	if _, err := skill.Install(ws, false); err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(ws, "rust")
	os.MkdirAll(proj, 0o755)
	plan.Save(filepath.Join(proj, "plan.draft.json"), draft())
	plan.Save(filepath.Join(proj, "plan.json"), final())

	s, err := Open(proj, filepath.Join(ws, skill.Rel))
	if err != nil {
		t.Fatal(err)
	}
	before := s.LessonsMD
	s.Approve(keys(s.Lessons)["cut-filler"]) // approve one, reject the rest
	if err := s.SaveGolden("rust"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(ws, skill.Rel, "references", "lessons.md"))
	es := Parse(string(after))
	if string(after) == before || len(es) != 1 || es[0].Key != "cut-filler" {
		t.Fatalf("lessons.md should hold exactly the approved lesson:\n%s", after)
	}
	if _, err := os.Stat(filepath.Join(ws, skill.Rel, "examples", "rust.json")); err != nil {
		t.Fatal("golden example not saved")
	}
	s2, _ := Open(proj, filepath.Join(ws, skill.Rel))
	if !s2.AlreadyLearned() {
		t.Fatal("same draft/final pair should be marked learned")
	}
}
