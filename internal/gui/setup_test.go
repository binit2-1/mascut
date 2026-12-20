package gui

import (
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestSaveScriptEstimatesTiming(t *testing.T) {
	s, _ := setup(t)
	info, err := s.NewProject(t.TempDir(), "Rust", "vertical")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := s.Setup(info.Dir)
	if st.Timed || st.Beats != 0 {
		t.Fatalf("a new project should be empty: %+v", st)
	}
	if err := s.SaveScript(info.Dir, "  "); err == nil {
		t.Fatal("an empty script should be refused")
	}
	if err := s.SaveScript(info.Dir, "Rust is fast. It has no garbage collector at all, which is wild."); err != nil {
		t.Fatal(err)
	}
	p, _ := plan.Load(filepath.Join(info.Dir, "plan.json"))
	if len(p.Beats) != 2 || p.Beats[0].Start != 0 || p.Beats[1].Start != p.Beats[0].End || p.Beats[0].End < 1.2 {
		t.Fatalf("beats %+v", p.Beats)
	}
	if st, _ = s.Setup(info.Dir); !st.Timed || st.Narration {
		t.Fatalf("setup %+v", st)
	}
	if _, err := s.PreviewDoc(info.Dir); err != nil {
		t.Fatalf("the preview should work from the script alone: %v", err)
	}
	if err := s.SyncToNarration(info.Dir); err == nil {
		t.Fatal("sync without narration should explain what to do")
	}
}
