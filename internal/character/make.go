package character

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/proc"
)

// rounds is how often the AI may look at its moods and correct them.
const rounds = 2

const poseHelp = `How a mood is written:
{"poses":{"head":{"rot":-6},"armR":{"rot":-70,"swing":4},"browL":{"rot":12,"y":-6}},"mouth":0.6,"eyes":"open","motion":"sway","hide":[3],"draw":[{"part":"body","svg":"<path d=\"...\" fill=\"#...\"/>"}]}
- poses: "rot" is degrees, positive turns clockwise on the screen, around the part's pivot. "x" and "y" move it, in the drawing's own units (y grows downwards). "sx","sy" stretch it. "swing" makes it wave to and fro by that many degrees. Parts: body, head, armL, armR, browL, browR, eyeL, eyeR. L is the left side of the picture. Head and arms move with the body; brows, eyes and mouth move with the head.
- mouth: -1 (very sad) to 1 (very happy). Mascut draws the mouth itself, in eight shapes, and moves it to the voice.
- eyes: open | wide | half | happy | closed. Mascut makes it blink.
- motion: still | sway | bounce | shake | sob.
- hide: pieces that are not shown in this mood. draw: new shapes, at most 12, in the drawing's own coordinates, colours and line width, on top of everything (or "under":true, behind the figure). "part" is what they move with; coordinates are those of the resting figure, before the part turns. "move" makes a small thing "fall" (a tear), "rise", "pulse" or "shake".
- An arm that has pieces of its own and cannot reach a pose by turning is better drawn anew: hide its pieces and draw sleeve, hand and fingers with simple shapes in the same style, starting at the same shoulder. Hands must look like hands: a palm with a thumb and fingers, or a fist. Draw outlines with the figure's own line colour and width.`

func moodList(ids []string) string {
	var b strings.Builder
	for _, m := range Moods {
		if ids == nil || slices.Contains(ids, m.ID) {
			fmt.Fprintf(&b, "- %q: %s\n", m.ID, m.About)
		}
	}
	return b.String()
}

// Make finds the parts of a new character and gives it its moods. dir holds
// the art of a PNG figure. sheet, when not empty, is where the final picture
// of all moods goes.
func Make(ctx context.Context, c *Character, dir, engine, sheet string, on func(agent.Event)) error {
	step := func(f string, a ...any) { on(agent.Event{Kind: "step", Text: fmt.Sprintf(f, a...)}) }
	e, err := newEasel(ctx)
	if err != nil {
		return err
	}
	defer e.close()
	defer proc.StayAwake("Making a character")()

	step("Taking the drawing apart")
	figure, err := e.ruled(c, dir)
	if err != nil {
		return err
	}
	images := []string{figure}
	about := `The character is one flat picture. It has no pieces, so leave "units" out everywhere, and "hide" too. Only the whole body can move ("body"), but you can draw on top of it. Give exact boxes for mouth and eyes, and "skin" as the exact colour right around the mouth: Mascut paints over the old mouth with it. Do not pose head, arms, brows or eyes by themselves; show the mood with body, eyes, mouth, motion and extras (brows drawn over the old ones, tears, sweat, sparkles). Its arms and hands are part of the picture and stay in sight, so never draw another arm, sleeve, hand or finger: it would have three.`
	if c.Art == "" {
		boxes, err := e.measure(c)
		if err != nil {
			return err
		}
		pieces, err := e.pieces(c)
		if err != nil {
			return err
		}
		images = append(images, pieces)
		var b strings.Builder
		b.WriteString("The second image shows each piece by itself with its number, over a faint figure. They are drawn in this order, from the back to the front:\n")
		for i, u := range c.Units {
			src := u.SVG
			if len(src) > 420 {
				src = src[:420] + "…"
			}
			fmt.Fprintf(&b, "%d: box x %g y %g w %g h %g", i, boxes[i][0], boxes[i][1], boxes[i][2], boxes[i][3])
			if u.Label != "" {
				fmt.Fprintf(&b, ", named %q", u.Label)
			}
			b.WriteString(" " + src + "\n")
		}
		about = b.String()
	}

	step("Finding the head, arms, eyes and mouth, and thinking up the moods")
	prompt := fmt.Sprintf(`You are an animator. The first image is a character with a grid of its own coordinates (view box %v). Turn it into a talking figure for videos.
%s

Answer with only JSON:
{"ink":"#rrggbb of its outlines, or its darkest colour","skin":"#rrggbb around the mouth",
"parts":{"head":{"units":[...],"pivot":[x,y]},"armL":{"units":[...],"pivot":[x,y]},"armR":{...},"eyeL":{"units":[...],"box":[centre x,centre y,width,height]},"eyeR":{...},"browL":{"units":[...],"pivot":[x,y]},"browR":{...},"mouth":{"units":[...],"box":[centre x,centre y,width,height]}},
"moods":{"explaining":{...}, ...}}
- Every piece belongs to one part at most. What is in none belongs to the body. "head" has everything that turns with it: hair, ears, hat, glasses, nose, cheeks, beard, face.
- The pivot of the head is the neck, of an arm the shoulder. Pieces that show both arms or both eyes at once cannot be split: then leave the part out.
- The mouth box is where the talking mouth goes: as wide as the character's normal smile, at least a fifth of the width of the face.
- Leave out parts the character does not have.

%s

The moods, all of them:
%s
A viewer has to read the mood in half a second at a small size, from the hands and the whole silhouette and not only the face. But these are the gestures of somebody telling a story, not a pantomime: "explaining", "open", "pointing", "idea" and "thinking" are seen most of the time and must look relaxed. Only "surprised", "sad", "angry", "disappointed" and "crying" are exaggerated. For the signs of a feeling (a vein of anger, tears, blushing cheeks) use "marks" and do not draw them yourself. Use "bounce", "shake" and "sob" for at most one mood each; the others stand still or sway. Keep the character's own style.`, c.View, about, poseHelp, moodList(nil))

	var last error
	for range 3 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: engine, Prompt: prompt, Images: images}, quiet(on))
		if err != nil {
			return err
		}
		next := c.copy()
		if last = next.take(answer); last == nil {
			if missing := next.Missing(); len(missing) > 0 {
				last = fmt.Errorf("these moods are missing: %v", missing)
			}
		}
		if last == nil {
			*c = *next
			c.measureSkin(dir)
			break
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the whole JSON again.", last)
	}
	if last != nil {
		return fmt.Errorf("the character could not be made: %w", last)
	}

	for i := range rounds {
		step("Looking at the moods, round %d", i+1)
		changed, err := c.improve(ctx, e, dir, engine, figure, on, "", nil)
		if err != nil {
			if ctx.Err() != nil {
				return err
			}
			step("Kept the moods as they are: %v", err)
			break
		}
		if len(changed) == 0 {
			break
		}
		step("Improved %s", strings.Join(changed, ", "))
	}
	return c.drawSheet(e, dir, sheet)
}

// Redo makes one mood again with a person's remark.
func Redo(ctx context.Context, c *Character, dir, engine, mood, remark, sheet string, on func(agent.Event)) error {
	if !slices.ContainsFunc(Moods, func(m MoodInfo) bool { return m.ID == mood }) {
		return fmt.Errorf("there is no mood %q", mood)
	}
	e, err := newEasel(ctx)
	if err != nil {
		return err
	}
	defer e.close()
	if c.Face != nil {
		if err := c.redoFace(ctx, e, dir, engine, mood, remark, on); err != nil {
			return err
		}
		return c.drawSheet(e, dir, sheet)
	}
	figure, err := e.ruled(c, dir)
	if err != nil {
		return err
	}
	on(agent.Event{Kind: "step", Text: "Changing the mood"})
	changed, err := c.improve(ctx, e, dir, engine, figure, on, remark, []string{mood})
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		return fmt.Errorf("the AI found nothing to change. Say it differently")
	}
	return c.drawSheet(e, dir, sheet)
}

func (c *Character) order() (ids []string) {
	for _, m := range Moods {
		if _, ok := c.Moods[m.ID]; ok {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func (c *Character) cells(ids []string) (out []cell) {
	for _, id := range ids {
		out = append(out, cell{id, 2, 1.2, id})
	}
	return out
}

func (c *Character) drawSheet(e *easel, dir, sheet string) error {
	if sheet == "" {
		return nil
	}
	file, err := e.sheet(c, dir, "final.png", c.cells(c.order()), 5)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(sheet), 0o755); err != nil {
		return err
	}
	return os.WriteFile(sheet, data, 0o644)
}

// improve shows the AI its moods and takes over what it corrects. It returns
// the moods that changed.
func (c *Character) improve(ctx context.Context, e *easel, dir, engine, figure string, on func(agent.Event), remark string, only []string) ([]string, error) {
	ids := only
	if ids == nil {
		ids = c.order()
	}
	cols := 5
	if len(ids) < 5 {
		cols = 2
	}
	sheet, err := e.sheet(c, dir, "look.png", c.cells(ids), cols)
	if err != nil {
		return nil, err
	}
	moods := map[string]Mood{}
	for _, id := range ids {
		moods[id] = c.Moods[id]
	}
	now, err := json.Marshal(map[string]any{"ink": c.Ink, "skin": c.Skin, "parts": c.Parts, "moods": moods})
	if err != nil {
		return nil, err
	}
	task := `Look at each mood like a strict animation director. Fix: an arm that is off its shoulder, bends the wrong way or covers the face; a hand that does not look like a hand; pieces of an old arm still showing; a mouth or eye in the wrong place, or the old mouth showing; a head that comes off the neck; extras floating in the wrong place; two moods that look alike; a mood nobody could name from its silhouette. If a mood is good, leave it out. If all are good, answer {"moods":{}}.`
	if remark != "" {
		task = fmt.Sprintf("The person who owns the character wants this mood changed:\n<remark>\n%s\n</remark>\nDo what they ask, and keep the rest of the mood.", remark)
	}
	if c.Art != "" {
		task += " The character is one flat picture whose arms and hands always stay in sight. Take away every arm, sleeve, hand or finger that was drawn on top, and draw no new ones."
	}
	prompt := fmt.Sprintf(`You are an animator. The first image is a character at rest with a grid of its own coordinates (view box %v). The second shows it in its moods, with the mouth open as when it talks.
%s

%s

How it is made now:
%s

The moods should be:
%s
Answer with only JSON: {"moods":{only the changed moods, each complete}, "parts":{only changed parts, complete}}`, c.View, task, poseHelp, now, moodList(ids))
	for try := range 2 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: engine, Prompt: prompt, Images: []string{figure, sheet}}, quiet(on))
		if err != nil {
			return nil, err
		}
		next := c.copy()
		if err = next.take(answer); err == nil {
			var changed []string
			for _, id := range next.order() {
				a, _ := json.Marshal(c.Moods[id])
				b, _ := json.Marshal(next.Moods[id])
				if string(a) != string(b) {
					changed = append(changed, id)
				}
			}
			*c = *next
			c.measureSkin(dir)
			return changed, nil
		}
		if try == 1 {
			return nil, err
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the JSON again.", err)
	}
	return nil, nil
}

// take reads an answer into the character.
func (c *Character) take(answer string) error {
	var r struct {
		Ink, Skin string
		Parts     map[string]Part
		Moods     map[string]Mood
	}
	if err := agent.Read(answer, &r); err != nil {
		return fmt.Errorf("it is not valid JSON: %w", err)
	}
	if r.Ink != "" {
		c.Ink = r.Ink
	}
	if r.Skin != "" {
		c.Skin = r.Skin
	}
	if c.Parts == nil {
		c.Parts = map[string]Part{}
	}
	if c.Moods == nil {
		c.Moods = map[string]Mood{}
	}
	maps.Copy(c.Parts, r.Parts)
	for id, m := range r.Moods {
		if slices.ContainsFunc(Moods, func(x MoodInfo) bool { return x.ID == id }) {
			c.Moods[id] = m
		}
	}
	return c.Check()
}

func quiet(on func(agent.Event)) func(agent.Event) {
	return func(e agent.Event) {
		if e.Kind != "text" { // the answer is data, not a message
			on(e)
		}
	}
}

// Draw makes the sheets of the character in dir again after its file was
// changed by hand. mouths, when not empty, gets a picture of its eight mouths
// in a friendly, a worried and an angry mood.
func Draw(ctx context.Context, dir, mouths string) error {
	c, err := Load(filepath.Join(dir, "character.json"))
	if err != nil {
		return err
	}
	e, err := newEasel(ctx)
	if err != nil {
		return err
	}
	defer e.close()
	if err := c.drawSheet(e, dir, filepath.Join(dir, Sheet)); err != nil || mouths == "" {
		return err
	}
	var cells []cell
	for _, mood := range []string{"explaining", "worried", "angry"} {
		for i, name := range []string{"closed", "slight", "wide", "round", "teeth", "open", "pucker", "f, v"} {
			cells = append(cells, cell{mood, i, 1.2, name})
		}
	}
	file, err := e.sheet(c, dir, "mouths.png", cells, 8)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return os.WriteFile(mouths, data, 0o644)
}
