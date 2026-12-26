package skill

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut"
)

// House is the style every AI job in Mascut starts from, whatever the user
// typed: a vague request must still give this kind of video.
const House = `You work inside Mascut, which makes one kind of video: fast, funny, meme-dense tech explainers in the Fireship "Code Report" style. Whatever the request leaves open (look, pace, tone, structure), this style decides. Never fall back to a generic slideshow, a presentation, or sentences on a black screen. Leave the style only where the user asks for something else in plain words.
- Plan first: every shot, cut, GIF, cutout and joke is decided before anything is made.
- The picture shows what the words say at that moment: the real person, the real product, the real logo.
- A cut every 2 to 2.5 seconds, something new every 1 to 1.5 seconds, always on the spoken word.
- Collages of cutouts, GIF stickers and memes carry the video. Text alone is the exception.
- Nothing covers text, a face or a logo. Never copy the channel's name, logo or title card.`

// Guide returns the skill's guides by name, after the house style. The guides
// are Mascut's own and always the built-in ones, so an old workspace never
// holds a video back. The lessons are the workspace's: they hold what Mascut
// learned from the user's corrections there.
func Guide(start string, names ...string) string {
	dir, err := "", error(nil)
	if start != "" {
		dir, err = Dir(start)
	}
	var b strings.Builder
	b.WriteString("<style>\n" + House + "\n</style>\n")
	for _, n := range append(names, "lessons") {
		var text []byte
		if dir != "" && err == nil && !owned["references/"+n+".md"] {
			text, _ = os.ReadFile(filepath.Join(dir, "references", n+".md"))
		}
		if len(text) == 0 {
			text, _ = mascut.Files.ReadFile("templates/skill/references/" + n + ".md")
		}
		if s := strings.TrimSpace(string(text)); s != "" {
			b.WriteString("<guide name=\"" + n + "\">\n" + s + "\n</guide>\n")
		}
	}
	return b.String()
}

// Pages are guides without the house style, for an AI that has it already.
func Pages(names ...string) string {
	var b strings.Builder
	for _, n := range names {
		if text, err := mascut.Files.ReadFile("templates/skill/references/" + n + ".md"); err == nil {
			b.WriteString("<guide name=\"" + n + "\">\n" + strings.TrimSpace(string(text)) + "\n</guide>\n")
		}
	}
	return b.String()
}
