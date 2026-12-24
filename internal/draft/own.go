package draft

import (
	"regexp"
	"slices"
	"strings"
)

// Asking for a video without pictures from the internet, in plain words.
var (
	noOutside = regexp.MustCompile(`(?i)\b(no|without|zero|avoid|skip|remove|don'?t (use|add|want|include)|not? any|bina)\s+(any\s+|all\s+|the\s+|use\s+|using\s+)*(external|outside|online|internet|third[- ]party|stock|downloaded|web)?\s*(memes?|gifs?|external media|media|(external|outside|online|internet|third[- ]party|stock|downloaded|web)\s+(media|pictures?|images?|photos?|clips?|videos?|footage|material|stuff|content))\b`)
	onlyOwn   = regexp.MustCompile(`(?i)\b(only (use )?(my )?own (material|media|pictures|content)|raw video|memes? (nahi|nahin|mat)|(मीम|मीम्स) (नहीं|मत|के बिना))|(बिना|बगैर) (मीम|मीम्स|किसी मीम)`)
	butOthers = regexp.MustCompile(`(?i)\b(real|but|only|just|with|keep|use)\s+(the\s+|real\s+|some\s+)*(photos?|pictures|footage|logos?|clips|screenshots?)\b`)
)

// WantsOwnOnly reports whether a request asks for a video without anything
// from the internet: "no memes and all", "without stock photos". Someone who
// asks for real photos instead of memes still gets them.
func WantsOwnOnly(request string) bool {
	if onlyOwn.MatchString(request) {
		return true
	}
	rest := noOutside.ReplaceAllString(request, " ")
	return rest != request && !butOthers.MatchString(rest)
}

// ownOnly switches the video to own material, once.
func (d *job) ownOnly(why string) {
	if d.pl.OwnOnly {
		return
	}
	d.pl.OwnOnly, d.o.OwnOnly = true, true
	d.drawnOnly()
	if why != "" {
		d.step("%s: only own material, nothing from the internet", why)
	}
}

const ownMedia = `This video uses only its own material: nothing is fetched from the internet. "media" and "names" are always empty lists, and no "asset" is ever named.
Draw every idea instead:
- "code": real, correct code or a terminal, at most 8 lines, with the line that matters highlighted.
- "diagram": boxes and arrows that arrive on their words.
- "counter": a number that rolls.
- "kinetic": two to four words, huge.
- "plain": the empty stage, built up with "text", "sticker", "arrow", "pointer" and "emoji" overlays, each on its word.`

const ownRules = `Rules for the first draft. A program checks them and rejects the draft otherwise:
- Only these shot types: code, diagram, counter, kinetic, keyword, emoji, title, plain. Never image, clip, footage, screen, cutout, logo or cards.
- No memes, GIFs, photos, logos, screenshots, quoted headlines or posts, not even described in words.
- A cut every 2 to 2.5 seconds, on the word it illustrates. No shot over 4 seconds unless it builds (diagram, counter, code, plain). A "plain" shot runs at most 5.5 seconds.
- Something changes every 1 to 1.5 seconds: text, a sticker, an arrow, a pointer, a punch zoom, or a cut. Nothing may stand still for 2 seconds.
- The first shot is at most 2 seconds.
- The picture shows what the words say at that moment. Prefer something that explains (code, a diagram, a number, a small scene of text and arrows) to a word on its own.
- Never two word cards (kinetic, keyword, title, emoji) in a row, never three shots of the same type in a row.
- A "plain" shot has at least 2 overlays, or the character.
- Transition effects on about 1 cut in 5 (glitch, bulge, wipe, smear, flash).
- Over 40 seconds: at least one diagram, 5 to 12 seconds, with a new item or arrow every second.
- "at" of every overlay is the start of the word it belongs to, copied from the word list. Never earlier than the word.
- The words that matter are on screen, big: names, numbers, the punchline. Two to four words, never the whole sentence.
- Keep overlays apart from each other and inside x 12-88, y 10-85.
- Leave out sounds and music: they are added at the end. No captions. Nothing sexual or degrading about a real person.`

// ownFiles is what changes in such a video when the person gave files.
const ownFiles = `

The person's own files are allowed, and only those: "image", "footage", "clip" and "cutout" shots and "image" overlays with one of the files listed under <own-files>. This overrides what is said against pictures here. "media" holds only cutouts "of" those files.`

func (o Options) rules() string {
	if o.OwnOnly && o.files {
		return ownRules + ownFiles
	}
	if o.OwnOnly {
		return ownRules
	}
	return boardRules + unconnected()
}

func (o Options) media() string {
	if o.OwnOnly {
		return ownMedia + o.narrator()
	}
	return mediaHelp + o.narrator()
}

// strip takes out what an AI asked for although only own material is allowed.
func (d *job) strip(b *board) {
	if d.o.OwnOnly {
		b.Names = nil
		b.Media = slices.DeleteFunc(b.Media, func(n *need) bool { return n.Of == "" })
	}
}

func ownScript(own, files bool) string {
	if own && files {
		return "The video shows the person's own pictures and clips listed above, and drawings: numbers, comparisons, steps, code, one strong word. Nothing else can be shown. Do not mention that."
	}
	if !own {
		return "Every sentence must give the editor something real to show: a person, a product, a logo, a place, a number, or a joke with a known meme."
	}
	return "The video uses no photos, logos, memes or clips. Every sentence must give the editor something to draw: a number, a comparison, a step in a process, a few lines of code, or one strong word. " + strings.TrimSpace("Do not mention that pictures are missing.")
}
