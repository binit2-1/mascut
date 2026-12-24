package draft

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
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

// hours count only where they are clearly the length: a video "on the 24 hours
// of Le Mans" is not a day long.
var hourWords = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?|an?|one|half an)[\s-]*(?:hours?|hrs?)[\s-]*(?:long\b|video\b|documentary\b)`)

// maxSeconds is no limit of Mascut's: it only stops a slip of the finger.
const maxSeconds = 4 * 3600

func lengthIn(text string) (seconds float64, ok bool) {
	if m := hourWords.FindStringSubmatch(text); m != nil {
		n, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			n = 1
		}
		if strings.HasPrefix(strings.ToLower(m[1]), "half") {
			n = 0.5
		}
		return max(10, min(n*3600, maxSeconds)), true
	}
	m := lengthWords.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	if strings.HasPrefix(strings.ToLower(m[2]), "m") || m[3] == "मिनट" {
		n *= 60
	}
	return max(10, min(n, maxSeconds)), true
}

// IdeaSeconds reads a length such as "30 sec" out of a request; 45 if none.
func IdeaSeconds(idea string) float64 {
	if s, ok := lengthIn(idea); ok {
		return s
	}
	return 45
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
	return d.tell(ctx, given)
}

// tell writes the script, unless there is one, has it read aloud and carries on
// as with a recording.
func (d *job) tell(ctx context.Context, given string) (*Result, error) {
	o := d.o
	d.step("Reading your idea")
	if err := d.research(ctx, o.Idea); err != nil {
		return nil, err
	}
	if err := d.know(ctx); err != nil {
		return nil, err
	}
	title, script := "", given
	var err error
	if given == "" {
		if title, script, err = d.writeWords(ctx); err != nil {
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
	d.pl.Audio.Voice = &plan.Reader{Engine: o.Voice.Engine, Voice: o.Voice.Voice}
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
	d.o.Audio, d.o.script, d.o.Resume = wav, script, false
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
