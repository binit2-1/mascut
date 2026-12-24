package character

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
)

// Drawing is a character the AI drew: an SVG file, ready for New, and the
// name it goes by.
type Drawing struct {
	File string `json:"file"`
	Name string `json:"name"`
}

const figureHelp = `It is seen from the front, standing, arms hanging a little away from the body, whole down to the hips or the feet, in the middle of viewBox="0 0 600 800" with a little room around it. The head is large, a third of the height or more, so its face can be read at a small size. Friendly, clean cartoon: outlines of one dark colour and one width with round ends, flat colours, one softer shadow colour where it helps. No background, no ground, no text.
`

const pieceHelp = `It will be animated, so use separate shapes for everything that can move, in this order from back to front, each in a <g> with a clear id: arm-left, arm-right (each whole, from the shoulder to a hand with a thumb and fingers, not joined with the body), body, neck, head, ears, hair, eye-left, eye-right (each a white, an iris and a pupil), brow-left, brow-right, nose, mouth (a small closed smile), and whatever else it wears, in the group of what it moves with. Left is the left side of the picture. Where one thing covers another, draw the covered part whole: the shoulder ends under the body's edge, the neck under the head. What is not a person, such as a robot or a cat, has its own kind of arms, eyes and brows, with the same ids.
Only path, rect, circle, ellipse, line, polyline, polygon, g and gradients, 80 shapes at most. The first thing in the SVG is <title> with its name: the one in the description, or a short fitting one.`

// Sketch draws a character from a description. With an SVG, such as the one an
// earlier call made, it changes that drawing in the way about says. With a
// picture it draws the same figure again, from pieces that can move.
func Sketch(ctx context.Context, about, file, engine string, on func(agent.Event)) (Drawing, error) {
	var out Drawing
	picture := file != "" && !isSVG(file)
	if about = strings.TrimSpace(about); about == "" && !picture {
		return out, errors.New("say what the character looks like")
	}
	step := func(s string) { on(agent.Event{Kind: "step", Text: s}) }
	e, err := newEasel(ctx)
	if err != nil {
		return out, err
	}
	defer e.close()

	task := fmt.Sprintf("Invent a cartoon character that will tell stories in videos, and draw it as an SVG. The person wants:\n<description>\n%s\n</description>\nIf that is a well-known character or a real person, do not copy them: draw somebody new of the same kind.\n", about)
	help := figureHelp + pieceHelp
	var original []string
	switch {
	case picture:
		clean := filepath.Join(e.work, "original.png")
		w, h, err := portrait(file, clean)
		if err != nil {
			return out, err
		}
		original, help = []string{clean}, pieceHelp
		task = fmt.Sprintf(`The first image is a character. Draw it again as an SVG, so that it can be animated. The picture is %d by %d pixels: use viewBox="0 0 %d %d" and keep every feature at its place in the picture, with its colours, shadows, outline width and proportions. The person who made it has to recognise it at once: copy the shape of the eyes, the hair and the clothes exactly, and do not make it prettier.
`, w, h, w, h)
		if about != "" {
			task += "The person also wants:\n<remark>\n" + about + "\n</remark>\n"
		}
		step("Drawing it again from pieces that can move")
	case file != "":
		old, err := os.ReadFile(file)
		if err != nil {
			return out, err
		}
		task = fmt.Sprintf("This is a cartoon character as an SVG:\n%s\nThe person wants this changed, and everything else kept:\n<remark>\n%s\n</remark>\n", old, about)
		step("Changing the drawing")
	default:
		step("Drawing the character")
	}
	svg, look, err := e.ask(ctx, agent.Request{Engine: engine, Images: original, Prompt: task + help + "\nAnswer with only the SVG."}, on)
	if err != nil {
		return out, err
	}

	// Nobody draws well with closed eyes: it sees its drawing once.
	step("Looking at the drawing")
	better, _, err := e.ask(ctx, agent.Request{Engine: engine, Images: append(original, look), Prompt: fmt.Sprintf(`You drew this character as an SVG, and the last image shows how it looks, with a grid of its coordinates.
%s
%s
%s
Look at it like a strict art director: an arm that is not joined to its shoulder, a hand that does not look like a hand, eyes or brows that sit unevenly, hair that floats or leaves the head bare, a neck that is missing, parts that stick out where they should not, dull or clashing colours, anything that is missing or different from what was asked for. Correct what is wrong and answer with only the whole SVG. If nothing is wrong, answer OK.`, svg, task, help)}, on)
	if err == nil {
		svg = better
	} else if ctx.Err() != nil {
		return out, err
	}

	cache, err := os.UserCacheDir()
	if err != nil {
		return out, err
	}
	out.File = filepath.Join(cache, "mascut", "sketches", fmt.Sprintf("%.6x.svg", sha256.Sum256([]byte(svg))))
	if err := os.MkdirAll(filepath.Dir(out.File), 0o755); err != nil {
		return out, err
	}
	if m := regexp.MustCompile(`(?s)<title[^>]*>([^<]{1,40})</title>`).FindStringSubmatch(svg); m != nil {
		out.Name = strings.TrimSpace(m[1])
	}
	return out, os.WriteFile(out.File, []byte(svg), 0o644)
}

// ask gets a drawing from the AI that Mascut can use, and a picture of it.
func (e *easel) ask(ctx context.Context, r agent.Request, on func(agent.Event)) (svg, picture string, err error) {
	prompt := r.Prompt
	for range 2 {
		answer, asked := agent.Ask(ctx, r, quiet(on))
		if asked != nil {
			return "", "", asked
		}
		if svg, err = svgIn(answer); err == nil {
			c := &Character{ID: "sketch"}
			if err = c.vector([]byte(svg)); err == nil && len(c.Units) < 8 {
				err = errors.New("it has too few separate pieces")
			}
			if err == nil {
				picture, err = e.ruled(c, "")
				return svg, picture, err
			}
		}
		if strings.TrimSpace(strings.Trim(answer, ".`\n ")) == "OK" {
			return "", "", err
		}
		r.Prompt = prompt + fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the whole SVG again.", err)
	}
	return "", "", fmt.Errorf("the AI sent no drawing that can be used: %w", err)
}

func svgIn(answer string) (string, error) {
	i, j := strings.Index(answer, "<svg"), strings.LastIndex(answer, "</svg>")
	if i < 0 || j < i {
		return "", errors.New("the AI sent no drawing. Try again, or use the picture as it is")
	}
	return answer[i : j+6], nil
}
