package draft

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/capture"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/validate"
)

const mediaHelp = `"media" lists every picture you need. Mascut fetches them. In a beat, refer to one as "@key".
{"key":"jensen","show":"Jensen Huang on stage in his leather jacket","how":"photo","query":"Jensen Huang","alts":["Jensen Huang keynote","Jensen Huang GTC"]}
how is one of:
- "photo": a real photo of a person, place, product or event (Wikimedia Commons, then Openverse). Short, literal queries work best: a name, or name + event.
- "cutout": the same, with the background removed. Use with visual type "cutout" (over a "bg" picture or plain) or as an "image" overlay. Ask for people and objects that stand out clearly.
- "logo": the exact brand name in lower case, for example "nvidia", "openai", "deepseek", "huawei".
- "footage": a few seconds of real video (YouTube search). Say in "show" what must be visible. Ask for news footage, keynotes, factory tours, demos. Never ask for Fireship videos.
- "meme": a reaction GIF with its background (Giphy), for a full-frame "clip" shot. Query the meme's own name.
- "sticker": a moving GIF sticker that is already transparent (Giphy). Simple things and characters: "dancing alarm clock", "explosion", "buff doge", "money falling". Use as an "image" overlay.
- "moving": a reaction GIF whose background Mascut removes, so the character moves freely over your shot. Needs one clear character. Use as an "image" overlay or a "cutout" shot. At most 3 per minute, they take long.
- "stock": a clean photo for a general idea (Unsplash), when nothing literal exists.
- "page": a screenshot of a real web page. Give "url" instead of "query". Mascut opens it and shows the headline, or the part a "#section" link points at. Documentation, changelogs, repositories, papers: the official, current page, and only a URL you found or are certain of.
- "record": a public website in use, filmed: a real page scrolls, a button is clicked, the result appears. Give "url" and "do", steps separated by semicolons, from: ` + capture.Help + `. Words are what stands on the page. 2 to 4 seconds in all, and the thing the narration is about happens last. Only for a site the narration is about, when seeing it move says more than a "page". An article or a documentation page always gets "mark" on the sentence the narration talks about, in the exact words of the page. Never log in, send a form or buy anything.
A key may be used by several shots only if they are far apart. Give 2 "alts" for photo, cutout, footage, meme, sticker and moving.
Searches fail. Give "else" for every cutout, footage, meme, sticker and moving that is not a certain person or product: another picture for the same words and the same place in the frame, a common thing or a famous meme everyone has: "else":{"show":"a toaster on its own","how":"cutout","query":"toaster"}.`

const boardRules = `Rules for the first draft. A program checks them and rejects the draft otherwise:
- A cut every 2 to 2.5 seconds, on the word it illustrates. No shot over 4 seconds unless it builds (diagram, counter, cards, code).
- Something changes every 1 to 1.5 seconds: a sticker, pointer, arrow, name tag, punch zoom, or cut. A still picture may never go 2 seconds without one.
- The first shot is at most 2 seconds.
- The picture shows what the words say at that moment: a named person is their real photo or footage, a named product is its logo or the real thing.
- Never bring in a product, project, company or web page the narration does not talk about, also not because its title or price happens to match a word. "My budget is a hundred dollars" is the amount and the feeling, not the page of some project that costs $100. A page is shown only where the narration talks about that page or what it reports, and the viewer can read the matching words on it.
- At least half of all shots show something real. Text-only shots (kinetic, keyword, title) at most 1 in 8, never two in a row. A sentence of the narration is never written on the screen. Logo shots at most 1 in 8.
- Every company, product, model and person the narration names is on screen when it is said: its logo, its photo or the thing itself. List them all in "names".
- Never the same picture in two shots in a row, never three shots of the same type in a row.
- Transition effects on about 1 cut in 5 (glitch, bulge, wipe, smear, flash).
- Over 40 seconds: exactly one diagram, 5 to 12 seconds, for the "how it works" part, with a new item or arrow every second.
- A name tag the first time a person is seen, never again for the same person.
- Tweet and headline cards only quote something real, word for word, with its link in the beat's "notes". Mascut opens every link and compares: a headline that is not on that page is thrown out. If you have no real source, use something else, and never pass a headline off as a "doc" card.
- A "doc" card quotes a real page the same way: its "text" word for word from the documentation, release notes, paper or filing it names in "title", with the link in "notes". It is looked up on that page too.
- Build, don't show. At least every 12 seconds one shot is a collage: "plain" (an empty black stage) or a real picture with 2 to 5 "image" overlays, each landing on the word it shows. A "plain" shot runs at most 5.5 seconds.
- At least every 5 seconds a picture without a background: a cutout, sticker or moving character. At least every 10 seconds a GIF: meme, sticker or moving.
- Use at least five different recipes from the collage guide in a minute. Choose memes with the meme guide.
- "at" of every overlay is the start of the word it belongs to, copied from the word list. Never earlier than the word.
- The words that matter are on screen, big: names, numbers, the punchline. Two to four words, never the whole sentence.
- Stickers: 1 to 4 words, funny or a hard fact from the narration, never a repeat of the sentence and never on top of words a GIF or card already has. Keep them off faces, off other pieces, and inside x 12-88, y 10-85. Name tags sit bottom left, so keep that corner free.
- Leave out sounds and music: they are added at the end. No captions. Never use Fireship's name, logo or title card. Nothing sexual or degrading about a real person, even if the narration jokes about it: illustrate another part of the sentence.`

// words lists a beat's words with their time inside the beat.
func wordTimes(beats []plan.Beat, words []transcript.Word) string {
	var b strings.Builder
	for _, bt := range beats {
		fmt.Fprintf(&b, "%s (%.2fs long):", bt.ID, bt.End-bt.Start)
		for _, w := range words {
			if w.Start >= bt.Start-0.01 && w.Start < bt.End-0.01 {
				fmt.Fprintf(&b, " %.2f %s |", max(0, w.Start-bt.Start), w.Text)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// standing is what stays the same in every question about the shots: the
// guides, the rules and how shots are written. Agents that keep it between
// questions read it for a fraction of the price.
func (o Options) standing() string {
	guides := o.guides(o.style("shots", "collage", "memes", "motion")...)
	if o.Engine != "claude" && !o.OwnOnly {
		guides = append(guides, "examples") // Claude does as well without
	}
	return fmt.Sprintf(`%s

%s

%s

How the shots and overlays are written:
<schema>
%s
</schema>`, skill.Guide(o.Dir, guides...), o.rules(), o.media(), schema(o.Dir))
}

func storyboardPrompt(o Options, spec plan.FormatSpec, times, sources string) string {
	web := ""
	if agent.Searches(o.Engine) {
		web = "You can search the web. Do it first, a few times: learn the story, the right spelling of every name, and find one or two real headlines with their links.\n"
		if o.OwnOnly {
			web = "You can search the web to get names, numbers and code right.\n"
		}
	}
	if sources != "" {
		web += sources
	}
	return clock() + fmt.Sprintf(`You are the editor. Turn this narration into a storyboard: the complete plan of every shot, cut, %s. Nothing is downloaded or drawn before it is approved.
%s
%sThe narration was transcribed by a machine, so names may be misspelled. Each beat lists its words with seconds from the start of that beat. All "at" values you write are seconds from the start of the beat.
<narration>
%s</narration>
The frame is %d×%d (%s).

Answer with only one JSON object:
{"title":"short video title","names":[{"say":"DeepSeek","media":"deepseeklogo"}],"beats":[{"id":"b01","text":"the narration of this beat with names spelled right and no other change","visual":{...},"shots":[{"at":2.1,"visual":{...}}],"overlays":[...],"notes":"source links"}],"media":[...]}
"names" has every company, product, model and person the narration names, spelled as in the word list, with the "media" key that shows it (a "logo" for companies and products, a "photo" or "cutout" for people).
Include every beat, in order.`, o.pieces(), web, languageRule(o.Language), times, spec.Width, spec.Height, spec.Name)
}

func (o Options) pieces() string {
	if o.OwnOnly {
		return "drawing, text and joke"
	}
	return "GIF, meme, cutout and joke"
}

func schema(dir string) string { return skill.Guide(dir, "plan-schema") }

// titlesPrompt is judgePrompt for a model that cannot see: the titles of the
// sources are all it has.
func titlesPrompt(needs []*need) string {
	var b strings.Builder
	for _, n := range needs {
		fmt.Fprintf(&b, "- %s: wanted: %s. Choices:", n.Key, n.Show)
		for i, c := range n.found {
			fmt.Fprintf(&b, " %c=%q", 'A'+i, c.title)
		}
		b.WriteString("\n")
	}
	return fmt.Sprintf(`For each picture in a video, choose the source whose title says most clearly that it shows what is wanted, or reject all of them.
%s
Reject ("pick":"") when no title fits: another person, product or meaning, a drawing or map where a photo is wanted, a video by the YouTube channel Fireship. A title that only shares a word is no match. For a video, "at" is the second to start at: 8 unless the title says otherwise.
Answer with only JSON: {"picks":{"<name>":{"pick":"A","at":0,"why":"few words"}}}`, b.String())
}

func judgePrompt(needs []*need) string {
	var b strings.Builder
	for _, n := range needs {
		fmt.Fprintf(&b, "- %s.jpg: wanted: %s. ", n.Key, n.Show)
		if n.How == "footage" {
			b.WriteString("This is one video as frames with their time (h:mm:ss). Pick \"A\" and give \"at\", the second where the best 4 seconds start. ")
			fmt.Fprintf(&b, "The video is called %q.\n", n.found[0].title)
			continue
		}
		b.WriteString("Choices:")
		for i, c := range n.found {
			fmt.Fprintf(&b, " %c=%q", 'A'+i, c.title)
		}
		b.WriteString("\n")
	}
	return fmt.Sprintf(`Each image shows choices for one picture in a video. Pick the best choice for each, or reject all of them.
%s
Reject ("pick":"") when none clearly shows what is wanted: wrong person or product, a different meaning, unreadable, mostly text, a big watermark, the mark of an AI video maker in any corner (Veo, Sora, Kling, Runway), a stock site's mark, or a shot made by the YouTube channel Fireship. For a photo of a person, trust the file name for who it is, and prefer a clear, large face. For a cutout, only one whole subject that stands clearly apart from its background: never a landscape, a crowd or a building with something small in it. For footage, avoid title cards, black frames, subtitles and presenters talking to the camera, unless that person is the one wanted.
If the choice you pick has words written in it, say where: "words":"bottom" or "words":"top". Otherwise "words":"none".
Answer with only JSON: {"picks":{"<key>":{"pick":"A","at":0,"words":"","why":"few words"}}}`, b.String())
}

// watchTask has one question look at the frames and change them. A separate
// critic was tried and was no better, see DECISIONS.md.
const watchTask = `The images show the finished draft: one frame per shot, with the beat and time in the corner. Look at every frame like a strict editor, next to the words spoken then.
Fix: a picture that does not fit the words, a wrong person, product or company logo, text covering a face or other text, text cut off or too small, an empty or ugly frame, a diagram box with nothing in it, a repeated picture where a new one is needed, a cutout with leftovers of its background, a watermark, two shots that look alike in a row, a joke that falls flat. %s If all is good, return {"beats":[],"media":[]}.`

func watchPrompt(o Options, b *board, times, media string) string {
	more := "Where a frame is only a plain picture or only words, build it up with a collage recipe: a cutout, a GIF sticker, a moving character."
	if o.OwnOnly {
		more = "Where a frame is only words, build it up with a diagram, code, a number, arrows or stickers."
	}
	return editPrompt(o, b, times, media, fmt.Sprintf(watchTask, more), nil)
}

func revisePrompt(o Options, b *board, times, media string, issues []string) string {
	task := "The checker rejected the draft. Fix every problem below, and change nothing else."
	if len(issues) == 0 {
		task = "The person who ordered the video read this plan and asks for the last change in their list. Change every beat it is about, and nothing else."
	}
	return editPrompt(o, b, times, media, task, issues)
}

func editPrompt(o Options, b *board, times, media, task string, issues []string) string {
	cur, _ := json.Marshal(b.Beats)
	list := ""
	if len(o.wishes) > 0 {
		list = "What the person asked for. This always wins over the style and the checker:\n- " + strings.Join(o.wishes, "\n- ") + "\n"
	}
	if len(issues) > 0 {
		list += "Problems:\n- " + strings.Join(issues, "\n- ") + "\n"
	}
	return fmt.Sprintf(`You are the editor. %s
%s%s
Words with their time in each beat ("at" is seconds from the start of the beat):
%s
Pictures you have:
%s
The current beats:
%s

Answer with only JSON: {"beats":[the changed beats, complete, with id, text, visual, shots, overlays, notes],"media":[only new pictures]}`, task, languageRule(o.Language), list, times, media, cur)
}

func messages(is []validate.Issue) []string {
	var out []string
	for _, i := range is {
		m := i.Msg
		if i.Beat != "" {
			m = i.Beat + ": " + m
		}
		out = append(out, m)
	}
	return out
}

// style is the usual guides, or only the one on motion: the others are about
// photos and memes.
func (o Options) style(names ...string) []string {
	if o.OwnOnly {
		return []string{"motion"}
	}
	return names
}

// guides adds the one on characters when the video has one.
func (o Options) guides(names ...string) []string {
	if o.figure != "" {
		names = append(names, "character")
	}
	return names
}

func (o Options) narrator() string {
	if o.figure == "" {
		return ""
	}
	return `

This video has a narrator: the owner's own drawn character, who speaks every word of the narration. Place it with {"type":"character","mood":"explaining","at":1.2} overlays, as the character guide says. It is not a picture for "media", and needs no "asset". It has to be on screen 50 to 75% of the time: beside the picture it talks about, or alone and big. Decide when and where it stands; its moods are gone over once more afterwards.`
}
