package gui

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/voice"
)

// NewPart is what to add to a video: a request, finished words or a recording.
type NewPart struct {
	Title   string  `json:"title,omitempty"` // for the person, from the AI chat
	Request string  `json:"request"`
	After   string  `json:"after"`   // a sentence, "start", or empty for the end
	Seconds float64 `json:"seconds"` // 0: taken from the request
	Script  string  `json:"script,omitempty"`
	Audio   string  `json:"audio,omitempty"` // a recording of the person
	File    int     `json:"file,omitempty"`  // the AI chat: number of the attached recording
	Cost    string  `json:"cost,omitempty"`  // of reading it, for a paid voice

	Engine  string       `json:"engine,omitempty"`
	Voice   voice.Choice `json:"voice"` // empty: the voice of the video
	Sounds  bool         `json:"sounds,omitempty"`
	Approve bool         `json:"approve,omitempty"`
}

func (n NewPart) options(dir string) draft.Options {
	return draft.Options{Dir: dir, Idea: n.Request, Script: n.Script, Audio: n.Audio, Seconds: n.Seconds, Voice: n.Voice, Engine: n.Engine, Sounds: n.Sounds, Looks: 1}
}

// ExtendVideo adds a part to a video. It reports its progress like CreateVideo.
func (s *Service) ExtendVideo(ctx context.Context, dir string, n NewPart, on func(agent.Event)) (ProjectInfo, error) {
	o := n.options(dir)
	o.On, o.Ask = on, s.asker(on)
	if n.Approve {
		o.Review = s.reviewer(on)
	}
	return s.created(draft.Extend(ctx, o, n.After))
}

// PartCost is about what reading a new part costs, or why it cannot be read.
func (s *Service) PartCost(dir string, n NewPart) (string, error) {
	_, p, err := openPlan(dir)
	if err != nil {
		return "", err
	}
	return partCost(p, n)
}

func partCost(p *plan.Plan, n NewPart) (string, error) {
	if n.Audio != "" {
		return "", nil
	}
	v, err := draft.PartVoice(p, n.Voice)
	if err != nil {
		return "", err
	}
	return voice.Cost(v.Engine, draft.PartLetters(n.options(""), p)), nil
}

// Unfinished says what was asked for in a draft that was stopped, or "".
func (s *Service) Unfinished(dir string) string {
	u := draft.UnfinishedOf(dir)
	switch {
	case u == nil:
		return ""
	case u.Extend:
		return "The new part of this video was not finished."
	}
	return "This video is not finished yet."
}

// CarryOn goes on with a draft or a new part that was stopped.
func (s *Service) CarryOn(ctx context.Context, dir, engine string, approve bool, on func(agent.Event)) (ProjectInfo, error) {
	o := draft.Options{Dir: dir, Engine: engine, Looks: 1, On: on, Ask: s.asker(on)}
	if approve {
		o.Review = s.reviewer(on)
	}
	return s.created(draft.Resume(ctx, o))
}

// GiveUp forgets a part that was stopped. The video stays as it is.
func (s *Service) GiveUp(dir string) error { return draft.GiveUp(dir) }

// partHelp tells the AI how the video gets longer.
func partHelp(p *plan.Plan, files int) string {
	if p.Duration() <= 0 {
		return ""
	}
	who := "The same voice reads it."
	if p.Audio.Voice == nil {
		who = `A person speaks in this video, so a new part needs their recording: attached, with "file": its number. Without one, do not use "extend": write them the words to record in the summary, and say they can attach the recording here, or choose a voice under "Add a part".`
	} else if files > 0 {
		who = `The same voice reads it, unless an attached file is a recording of the part: then add "file": its number.`
	}
	return fmt.Sprintf(`The video can grow. For anything that needs new narration (longer, another scene, an example, what happened next, a new opening or ending) answer with "extend":[{"title":"a few words","request":"what the part tells, in 1 to 4 sentences with everything the person asked for","after":"b05","seconds":30}]. "after" is the sentence it follows, "start" for the very beginning, "" for the end. Choose the place where it fits best, unless they say it. Mascut then writes it, has it read and makes its shots in the style of the video, in this same project. %s
Asked to make it longer: one part. Asked for ideas or suggestions for scenes: 2 to 4 different ones, and the person picks. With "extend", leave edits and say empty. "seconds" is the length of the part, not of the whole video. For a whole new video of its own, say that "Create a new video" is the way.
`, who)
}

// parts checks the parts an AI wants to add and says what they cost.
func parts(p *plan.Plan, q AgentRequest, r *AgentProposal) error {
	if len(r.Extend) == 0 {
		return nil
	}
	if len(r.Edits)+len(r.Say) > 0 || r.Voice != nil {
		return fmt.Errorf("a new part must be the only change: leave edits, say and voice out")
	}
	if len(r.Extend) > 4 {
		return fmt.Errorf("suggest at most 4 parts")
	}
	for i := range r.Extend {
		n := &r.Extend[i]
		n.Engine, n.Audio, n.Script, n.Voice = "", "", "", voice.Choice{}
		if strings.TrimSpace(n.Request) == "" {
			return fmt.Errorf("a new part needs a request that says what it tells")
		}
		if _, err := pipeline.PlaceOf(p, n.After); err != nil {
			return err
		}
		if n.Seconds != 0 {
			n.Seconds = max(5, n.Seconds)
		}
		if n.File != 0 {
			if n.File < 1 || n.File > len(q.Files) {
				return fmt.Errorf("file needs the number of an attached recording")
			}
			n.Audio = q.Files[n.File-1]
			if _, err := os.Stat(n.Audio); err != nil {
				return err
			}
		}
		var err error
		if n.Cost, err = partCost(p, *n); err != nil {
			return err
		}
	}
	r.Extend = slices.Clip(r.Extend)
	return nil
}
