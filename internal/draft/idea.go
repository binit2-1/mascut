package draft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/voice"
)

// wordsPerSecond is how fast the house style talks: about 200 words a minute.
func wordsPerSecond(language string) float64 {
	if language == "hi" {
		return 3.0 // measured on two readings: 2.98 and 3.16
	}
	return 3.3
}

var lengthWords = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)[\s-]*(?:(seconds?|secs?|s|minutes?|mins?|m)\b|(सेकंड|सेकेंड|मिनट))`)

// IdeaSeconds reads a length such as "30 sec" out of a request; 45 if none.
func IdeaSeconds(idea string) float64 {
	m := lengthWords.FindStringSubmatch(idea)
	if m == nil {
		return 45
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	if strings.HasPrefix(strings.ToLower(m[2]), "m") || m[3] == "मिनट" {
		n *= 60
	}
	return max(10, min(n, 600))
}

// IdeaLetters is about how many characters the script for a request will have,
// for showing what a paid voice will cost.
func IdeaLetters(idea, language string) int {
	return int(IdeaSeconds(idea) * wordsPerSecond(language) * 6)
}

// FromIdea makes a whole first draft from one line such as "a video on Go in
// 30 seconds": it writes the script in the house style, has it read aloud, and
// carries on exactly as with a recording.
func FromIdea(ctx context.Context, o Options) (*Result, error) {
	given := strings.TrimSpace(o.Script)
	if given != "" {
		o.Idea = given
		o.Seconds = float64(len(strings.Fields(given))) / wordsPerSecond(o.Voice.Language)
	}
	if strings.TrimSpace(o.Idea) == "" {
		return nil, errors.New("say what the video is about")
	}
	o.Language = o.Voice.Language
	if o.Seconds == 0 {
		o.Seconds = IdeaSeconds(o.Idea)
	}
	if err := voice.Ready(o.Voice); err != nil {
		return nil, err
	}
	d, err := begin(o)
	if err != nil {
		return nil, err
	}
	defer d.close()
	d.step("Reading your idea")
	if err := d.research(ctx, o.Idea); err != nil {
		return nil, err
	}
	title, script := "", given
	if given == "" {
		d.step("Writing the script for %.0f seconds", o.Seconds)
		if title, script, err = writeScript(ctx, o, d.brief(true)); err != nil {
			return nil, err
		}
	}
	if title, script, err = d.reviewScript(ctx, title, script); err != nil {
		return nil, err
	}
	if o.Title == "" && title != "" {
		d.pl.Title, d.o.Title = title, title
		d.slug = slugOf(title)
	}
	if err := d.pr.Save(d.pl); err != nil {
		return nil, err
	}
	if cost := voice.Cost(o.Voice.Engine, len([]rune(script))); cost != "" {
		d.step("Reading it aloud, %s", cost)
	} else {
		d.step("Reading it aloud")
	}
	wav := filepath.Join(d.work, "voice.wav")
	if err := voice.Say(ctx, o.Voice, script, wav, o.Seconds); err != nil {
		return nil, err
	}
	d.pl.Audio.Voice = &plan.Reader{Engine: o.Voice.Engine, Voice: o.Voice.Voice}
	d.o.Audio, d.o.script = wav, script
	return d.make(ctx)
}

// languageRule tells the AI to work in Hindi; English needs no telling.
func languageRule(language string) string {
	if language != "hi" {
		return ""
	}
	return `The video is in Hindi. The title, the narration and all text on screen (stickers, cards, labels, name tags) are in everyday spoken Hindi, in Devanagari, the way young Indians talk about tech: common English words are fine, written in Devanagari in the narration. Company and product names on screen stay in Latin letters. "query", "alts" and "show" of pictures stay in English, because the picture sites are searched in English. The jokes should work for people in India.
`
}

func writeScript(ctx context.Context, o Options, sources string) (title, script string, err error) {
	web := ""
	if o.Engine == "claude" {
		web = "Search the web first, two or three times: get today's facts, names, numbers and dates right.\n"
	}
	web = clock() + web + sources
	target := int(o.Seconds * wordsPerSecond(o.Language))
	prompt := fmt.Sprintf(`%s
Write the narration for a video from this request:
<request>
%s
</request>
The request may be vague. Then choose the angle yourself: the most surprising true story, conflict or absurd fact about the topic. Never an encyclopedia entry.
%sLength: %.0f seconds, so %d words, give or take 8. Every sentence must give the editor something real to show: a person, a product, a logo, a place, a number, or a joke with a known meme.
It is read by a machine voice: write numbers and symbols the way they are spoken when it would stumble ("C plus plus"), no headings, no stage directions, no emoji.
%sAnswer with only JSON: {"title":"a lowercase teaser of 4 to 8 words","script":"the whole narration"}`,
		skill.Guide(o.Dir, "script"), o.Idea, web, o.Seconds, target, languageRule(o.Language))
	var last error
	for range 2 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: o.Engine, Prompt: prompt, Web: true, Effort: "medium"}, func(e agent.Event) {
			if e.Kind != "text" {
				o.On(e)
			}
		})
		if err != nil {
			return "", "", err
		}
		raw, _ := agent.JSON(answer)
		var r struct{ Title, Script string }
		if last = json.Unmarshal([]byte(raw), &r); last == nil && strings.TrimSpace(r.Script) == "" {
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
