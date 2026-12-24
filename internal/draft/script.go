package draft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/skill"
)

const (
	onePiece = 240.0 // seconds of script that are written with one question
	chapter  = 150.0 // about how long a chapter of a longer one is
)

// chapters is a long script while it is written. It is kept, so a stopped one
// goes on with the chapter it had reached.
type chapters struct {
	Title    string   `json:"title"`
	Chapters []string `json:"chapters"`
	Texts    []string `json:"texts"`
}

// writeWords has the whole narration written: in one go, or for a long video
// chapter by chapter after an outline.
func (d *job) writeWords(ctx context.Context) (title, script string, err error) {
	if d.o.Seconds <= onePiece {
		d.step("Writing the script for %.0f seconds", d.o.Seconds)
		return d.passage(ctx, "", d.o.Seconds)
	}
	file := d.pr.Path(".mascut", "script.json")
	var c chapters
	if data, err := os.ReadFile(file); err != nil || !d.o.Resume || json.Unmarshal(data, &c) != nil || len(c.Chapters) == 0 {
		n := int(math.Round(d.o.Seconds / chapter))
		d.step("Planning a story of %.0f minutes in %d chapters", d.o.Seconds/60, n)
		prompt := fmt.Sprintf(`%s
%sLength: %.0f minutes, in %d chapters of about %d words. Do not write the narration yet, only its outline.
One story carries the whole video: a question is opened in the first chapter and answered in the last. Every chapter has its own surprise, its own facts, and ends so that the next one has to be heard. Nothing is told twice.
Answer with only JSON: {"title":"a lowercase teaser of 4 to 8 words","chapters":["what this chapter tells, in 2 to 4 sentences: the point, the facts, names and numbers, the joke or question it ends on"]}`,
			d.assignment(), languageRule(d.o.Language), d.o.Seconds/60, n, int(chapter*wordsPerSecond(d.o.Language)))
		c = chapters{}
		if err := d.small(ctx, agent.Request{Prompt: prompt, Web: true, Effort: "medium"}, &c); err != nil {
			return "", "", fmt.Errorf("the outline could not be written: %w", err)
		}
		if len(c.Chapters) == 0 {
			return "", "", errors.New("the outline came back empty. Try again")
		}
		c.Texts = nil
	}
	each := d.o.Seconds / float64(len(c.Chapters))
	for i := len(c.Texts); i < len(c.Chapters); i++ {
		d.step("Writing chapter %d of %d", i+1, len(c.Chapters))
		var s strings.Builder
		fmt.Fprintf(&s, "This is a long video called %q. Its outline:\n", c.Title)
		for j, what := range c.Chapters {
			fmt.Fprintf(&s, "%d. %s\n", j+1, what)
		}
		if i > 0 {
			done := strings.Fields(strings.Join(c.Texts, " "))
			fmt.Fprintf(&s, "The narration so far ends like this:\n<narration>\n%s\n</narration>\n", strings.Join(done[max(0, len(done)-350):], " "))
		}
		fmt.Fprintf(&s, "Write only chapter %d now. ", i+1)
		if i > 0 {
			s.WriteString("Go straight on from the last sentence: no greeting, no summary, nothing told twice. ")
		}
		if i+1 < len(c.Chapters) {
			s.WriteString("The video goes on after it, so do not say goodbye.\n")
		} else {
			s.WriteString("It ends the video.\n")
		}
		_, text, err := d.passage(ctx, s.String(), each)
		if err != nil {
			return "", "", err
		}
		c.Texts = append(c.Texts, strings.TrimSpace(text))
		if data, err := json.MarshalIndent(c, "", " "); err == nil {
			_ = os.WriteFile(file, data, 0o644)
		}
	}
	return c.Title, strings.Join(c.Texts, "\n\n"), nil
}

// assignment is what every question about the script begins with.
func (d *job) assignment() string {
	web := ""
	if agent.Searches(d.o.Engine) {
		web = "Search the web first, two or three times: get today's facts, names, numbers and dates right.\n"
	}
	task := fmt.Sprintf(`Write the narration for a video from this request:
<request>
%s
</request>
The request may be vague. Then choose the angle yourself: the most surprising true story, conflict or absurd fact about the topic. Never an encyclopedia entry.`, d.o.Idea)
	if d.o.story != "" {
		task = d.o.story
	}
	return skill.Guide(d.o.Dir, "script") + "\n" + task + "\n" + clock() + web + d.brief(true) + d.mineFor() +
		ownScript(d.o.OwnOnly, d.o.files) + "\n"
}

// passage writes narration of a given length: the whole, or what part says.
func (d *job) passage(ctx context.Context, part string, seconds float64) (title, script string, err error) {
	target := int(seconds * wordsPerSecond(d.o.Language))
	prompt := fmt.Sprintf(`%s%sLength: %.0f seconds, so %d words, give or take %d.
It is read by a machine voice: write numbers and symbols the way they are spoken when it would stumble ("C plus plus"), no headings, no stage directions, no emoji.
%sAnswer with only JSON: {"title":"a lowercase teaser of 4 to 8 words","script":"the whole narration"}`,
		d.assignment(), part, seconds, target, max(8, target/20), languageRule(d.o.Language))
	var last error
	for range 2 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: d.o.Engine, Prompt: prompt, Web: true, Effort: "medium"}, func(e agent.Event) {
			if e.Kind != "text" {
				d.o.On(e)
			}
		})
		if err != nil {
			return "", "", err
		}
		var r struct{ Title, Script string }
		if last = agent.Read(answer, &r); last == nil && strings.TrimSpace(r.Script) == "" {
			last = errors.New("the script is empty")
		}
		if last == nil {
			n := len(strings.Fields(r.Script))
			if math.Abs(float64(n-target)) <= max(12, float64(target)*0.2) {
				return r.Title, r.Script, nil
			}
			title, script = r.Title, r.Script
			last = fmt.Errorf("it has %d words, not %d", n, target)
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the whole JSON again.", last)
	}
	if script != "" {
		return title, script, nil // the pace of the voice evens it out
	}
	return "", "", fmt.Errorf("the script could not be written: %w", last)
}
