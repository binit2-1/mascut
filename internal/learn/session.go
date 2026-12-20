package learn

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
)

// Session holds one learning pass over a project. The CLI and the GUI
// both drive it: show Lessons, call Approve for each yes, then Save.
type Session struct {
	ProjectDir, SkillDir string
	Draft, Final         *plan.Plan
	Changes              []Change
	Lessons              []Lesson
	LessonsMD, SkillMD   string
	approved, promoted   []string
	golden               string
}

// markerName records which draft/final pair was already learned from.
const markerName = ".mascut-learned"

// Open diffs plan.draft.json against plan.json in projectDir.
func Open(projectDir, skillDir string) (*Session, error) {
	s := &Session{ProjectDir: projectDir, SkillDir: skillDir}
	var err error
	if s.Draft, err = plan.Load(filepath.Join(projectDir, "plan.draft.json")); err != nil {
		return nil, fmt.Errorf("no agent draft to learn from (%v): the agent runs `mascut plan freeze` before you edit", err)
	}
	if s.Final, err = plan.Load(filepath.Join(projectDir, "plan.json")); err != nil {
		return nil, err
	}
	lm, err := os.ReadFile(s.lessonsPath())
	if err != nil {
		return nil, err
	}
	sm, err := os.ReadFile(s.skillPath())
	if err != nil {
		return nil, err
	}
	s.LessonsMD, s.SkillMD = string(lm), string(sm)
	s.Changes = Diff(s.Draft, s.Final)
	s.Lessons = Propose(s.Changes)
	return s, nil
}

func (s *Session) lessonsPath() string { return filepath.Join(s.SkillDir, "references", "lessons.md") }
func (s *Session) skillPath() string   { return filepath.Join(s.SkillDir, "SKILL.md") }
func (s *Session) markerPath() string  { return filepath.Join(s.ProjectDir, markerName) }

// fingerprint identifies the (draft, final) pair.
func (s *Session) fingerprint() string {
	a, _ := os.ReadFile(filepath.Join(s.ProjectDir, "plan.draft.json"))
	b, _ := os.ReadFile(filepath.Join(s.ProjectDir, "plan.json"))
	h := sha256.Sum256(append(a, b...))
	return hex.EncodeToString(h[:])
}

// AlreadyLearned reports whether this exact draft/final pair was learned.
func (s *Session) AlreadyLearned() bool {
	b, err := os.ReadFile(s.markerPath())
	return err == nil && strings.TrimSpace(string(b)) == s.fingerprint()
}

// Hunk shows what approving lesson l would change.
func (s *Session) Hunk(l Lesson) Hunk { return HunkFor(s.LessonsMD, l) }

// Approve applies a lesson (human said yes).
func (s *Session) Approve(l Lesson) {
	s.LessonsMD = Apply(s.LessonsMD, l)
	s.approved = append(s.approved, l.Key)
}

// Promotable lists approved-enough lessons not yet in SKILL.md.
func (s *Session) Promotable() []Entry { return Promotable(s.LessonsMD, s.SkillMD) }

// Promote moves a lesson into SKILL.md (human said yes).
func (s *Session) Promote(e Entry) {
	s.SkillMD = Promote(s.SkillMD, e)
	s.promoted = append(s.promoted, e.Key)
}

// SaveGolden stores the final plan as an approved example (human said yes).
// File paths are stripped so the example is portable.
func (s *Session) SaveGolden(name string) error {
	p := *s.Final
	p.Assets = map[string]plan.Asset{}
	for id, a := range s.Final.Assets {
		a.File = filepath.Base(a.File)
		p.Assets[id] = a
	}
	p.Audio.Narration, p.Audio.Transcript = "", ""
	s.golden = filepath.Join(s.SkillDir, "examples", name+".json")
	return plan.Save(s.golden, &p)
}

// Save writes the approved changes and commits them to the workspace git.
func (s *Session) Save() (committed bool, err error) {
	if len(s.approved) > 0 {
		if err := os.WriteFile(s.lessonsPath(), []byte(s.LessonsMD), 0o644); err != nil {
			return false, err
		}
	}
	if len(s.promoted) > 0 {
		if err := os.WriteFile(s.skillPath(), []byte(s.SkillMD), 0o644); err != nil {
			return false, err
		}
	}
	if err := os.WriteFile(s.markerPath(), []byte(s.fingerprint()+"\n"), 0o644); err != nil {
		return false, err
	}
	if len(s.approved)+len(s.promoted) == 0 && s.golden == "" {
		return false, nil
	}
	msg := fmt.Sprintf("mascut learn %s: %d lesson(s), %d promotion(s)", filepath.Base(s.ProjectDir), len(s.approved), len(s.promoted))
	if s.golden != "" {
		msg += ", golden " + filepath.Base(s.golden)
	}
	workspace := filepath.Dir(filepath.Dir(filepath.Dir(s.SkillDir))) // <ws>/.claude/skills/mascut-video
	return skill.Commit(workspace, msg)
}
