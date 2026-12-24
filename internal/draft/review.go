package draft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Review is something a person approves before the draft goes on: the script
// before it is read aloud, and the shots before anything is downloaded.
type Review struct {
	Stage  string `json:"stage"` // script | shots
	Title  string `json:"title"`
	Script string `json:"script,omitempty"`
	Words  int    `json:"words,omitempty"`
	Cost   string `json:"cost,omitempty"`  // what reading it aloud will cost, for a paid voice
	Shots  string `json:"shots,omitempty"` // a short count of what will be found and made
	Moods  string `json:"moods,omitempty"` // the character's moods, each with the words it is for
	Note   string `json:"note,omitempty"`  // why the last change was not made
	Parts  int    `json:"parts,omitempty"` // of a long video: the plan is the first of so many
	Dir    string `json:"dir"`             // where script.txt and storyboard.md are
}

// Decision is the answer. With no Change the draft goes on.
type Decision struct {
	Script string `json:"script,omitempty"` // the script as edited by hand
	Change string `json:"change,omitempty"` // what should be different, in plain words
}

// reviewScript waits until the person is happy with the script.
func (d *job) reviewScript(ctx context.Context, title, script string) (string, string, error) {
	note := ""
	for {
		if err := os.WriteFile(d.pr.ScriptPath(), []byte(script+"\n"), 0o644); err != nil {
			return "", "", err
		}
		d.o.On(agent.Event{Kind: "script", Text: script})
		if d.o.Review == nil {
			return title, script, nil
		}
		d.step("Waiting for you to approve the script")
		var a Decision
		var err error
		d.person(func() {
			a, err = d.o.Review(ctx, Review{Stage: "script", Dir: d.pr.Dir, Title: title, Script: script, Words: len(strings.Fields(script)),
				Cost: voice.Cost(d.o.Voice.Engine, len([]rune(script))), Note: note})
		})
		if err != nil {
			return "", "", err
		}
		if s := strings.TrimSpace(a.Script); s != "" {
			script = s
		}
		if a.Change = strings.TrimSpace(a.Change); a.Change == "" {
			if err := os.WriteFile(d.pr.ScriptPath(), []byte(script+"\n"), 0o644); err != nil {
				return "", "", err
			}
			d.o.On(agent.Event{Kind: "script", Text: script})
			return title, script, nil
		}
		d.step("Changing the script")
		if WantsOwnOnly(a.Change) {
			d.ownOnly("As you asked")
		}
		note = ""
		t, s, err := d.rewrite(ctx, title, script, a.Change)
		if err != nil {
			if ctx.Err() != nil {
				return "", "", err
			}
			d.logf("rewrite: %v", err)
			note = "That change did not work. Try to say it differently."
			continue
		}
		title, script = t, s
	}
}

func (d *job) rewrite(ctx context.Context, title, script, change string) (string, string, error) {
	var r struct{ Title, Script string }
	err := d.small(ctx, agent.Request{Web: true, Effort: "medium", Prompt: fmt.Sprintf(`%s
This is the narration of a video, titled %q:
<script>
%s
</script>
The person who ordered it asks for this change:
<change>
%s
</change>
Make exactly that change, also where the style above says otherwise, and keep every other sentence as it is. Keep the facts right.
%s%sAnswer with only JSON: {"title":"...","script":"the whole narration"}`,
		skill.Guide(d.o.Dir, "script"), title, script, change, d.brief(true)+d.mineFor(), languageRule(d.o.Language))}, &r)
	if err == nil && strings.TrimSpace(r.Script) == "" {
		err = errors.New("the script came back empty")
	}
	if r.Title == "" {
		r.Title = title
	}
	return r.Title, strings.TrimSpace(r.Script), err
}

// reviewShots waits until the person is happy with the plan. It is saved
// first, so a draft closed while it waits can be resumed.
func (d *job) reviewShots(ctx context.Context, times string) error {
	note := ""
	for d.o.Review != nil && !d.board.Approved {
		d.keep()
		d.o.On(agent.Event{Kind: "plan", Text: d.outline()})
		d.step("Waiting for you to approve the plan")
		var a Decision
		var err error
		d.person(func() {
			a, err = d.o.Review(ctx, Review{Stage: "shots", Dir: d.pr.Dir, Title: d.pl.Title, Shots: d.summary(), Moods: d.moods(), Note: note})
		})
		if err != nil {
			return err
		}
		if a.Change = strings.TrimSpace(a.Change); a.Change == "" {
			break
		}
		// Later rounds fix the style by themselves. They must not undo this.
		d.board.Wishes = append(d.board.Wishes, a.Change)
		d.o.wishes = d.board.Wishes
		d.step("Changing the plan")
		if WantsOwnOnly(a.Change) && !d.pl.OwnOnly {
			d.ownOnly("As you asked")
			if err := d.pr.Save(d.pl); err != nil {
				return err
			}
		}
		note = ""
		b, err := d.ask(ctx, agent.Request{Prompt: revisePrompt(d.o, d.board, times, d.inventory(), nil), Effort: "medium"})
		if err != nil {
			if ctx.Err() != nil {
				return err
			}
			d.logf("change the plan: %v", err)
			note = "That change did not work. Try to say it differently."
			continue
		}
		if len(b.Beats) == 0 {
			note = "The AI found nothing to change for that. Say which part you mean."
			continue
		}
		d.merge(b)
		if err := d.approve(ctx, times); err != nil {
			return err
		}
	}
	d.board.Approved = true
	d.keep()
	return nil
}

// begun reports whether pictures were already found, so the plan was agreed.
func (d *job) begun() bool {
	for _, n := range d.needs {
		if n.Asset != "" {
			return true
		}
	}
	return false
}

// ReviewEvent is a review as an event for the app.
func ReviewEvent(r Review) agent.Event {
	b, _ := json.Marshal(r)
	return agent.Event{Kind: "review", Text: string(b)}
}
