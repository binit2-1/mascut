package gui

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/plan"
)

// CharacterInfo is a saved character. Data is its character.json with its
// pictures as addresses in "urls", ready for the renderer.
type CharacterInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Data string `json:"data"`
}

func characterInfo(c *character.Character) (CharacterInfo, error) {
	dir, err := character.Dir(c.ID)
	if err != nil {
		return CharacterInfo{}, err
	}
	urls, err := c.Pictures(dir)
	if err != nil {
		return CharacterInfo{}, err
	}
	data, err := json.Marshal(struct {
		*character.Character
		URLs map[string]string `json:"urls"`
	}{c, urls})
	return CharacterInfo{c.ID, c.Name, string(data)}, err
}

// Characters lists the saved characters.
func (s *Service) Characters() ([]CharacterInfo, error) {
	list, err := character.List()
	if err != nil {
		return nil, err
	}
	out := []CharacterInfo{}
	for _, c := range list {
		if i, err := characterInfo(c); err == nil {
			out = append(out, i)
		}
	}
	return out, nil
}

// CharacterMoods are the moods every character has, in order.
func (s *Service) CharacterMoods() []character.MoodInfo { return character.Moods }

// NewCharacter makes a character and its moods from an SVG or a picture.
func (s *Service) NewCharacter(ctx context.Context, file, name, engine string, redraw bool, on func(agent.Event)) (CharacterInfo, error) {
	return shown(character.New(ctx, file, name, engine, redraw, on))
}

// Sketch is a character the AI drew from a description, to look at before it
// gets its moods.
type Sketch struct {
	character.Drawing
	Picture string `json:"picture"` // a data address
}

// DrawCharacter draws one from a description, or changes an earlier drawing.
func (s *Service) DrawCharacter(ctx context.Context, about, file, engine string, on func(agent.Event)) (Sketch, error) {
	d, err := character.Sketch(ctx, about, file, engine, on)
	if err != nil {
		return Sketch{}, err
	}
	data, err := os.ReadFile(d.File)
	return Sketch{d, "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(data)}, err
}

// SampleCharacter adds the one that comes with Mascut.
func (s *Service) SampleCharacter() (CharacterInfo, error) { return shown(character.Sample()) }

// ChangeMood makes one mood again, with a remark in the person's words.
func (s *Service) ChangeMood(ctx context.Context, id, mood, remark, engine string, on func(agent.Event)) (CharacterInfo, error) {
	return shown(character.Change(ctx, id, mood, remark, engine, on))
}

// MoodPicture shows a picture of the person's own for one mood; "" goes back.
func (s *Service) MoodPicture(ctx context.Context, id, mood, file string) (CharacterInfo, error) {
	return shown(character.Picture(ctx, id, mood, file))
}

// RenameCharacter gives it another name.
func (s *Service) RenameCharacter(id, name string) (CharacterInfo, error) {
	return shown(character.Rename(id, name))
}

// RemoveCharacter deletes it. Videos that use it keep their own copy.
func (s *Service) RemoveCharacter(id string) error { return character.Remove(id) }

func shown(c *character.Character, err error) (CharacterInfo, error) {
	if err != nil {
		return CharacterInfo{}, err
	}
	return characterInfo(c)
}

// AddCharacter puts a character on the video at a time. One undo step.
func (s *Service) AddCharacter(dir, revision, id, mood string, at float64) (EditResult, error) {
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		asset, err := character.Use(id, dir, pl)
		if err != nil {
			return plan.Ref{}, err
		}
		refs, err := pl.ApplyAll([]plan.Edit{{Op: "insert", Start: at, End: at + 3, Overlay: &plan.Overlay{Type: "character", Asset: asset, Mood: mood}}})
		if err != nil || len(refs) == 0 {
			return plan.Ref{}, err
		}
		return refs[0], nil
	})
}
