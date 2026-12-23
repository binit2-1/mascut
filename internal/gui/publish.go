package gui

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/publish"
)

// Thumb is a thumbnail with its picture, ready to show.
type Thumb struct {
	publish.Thumb
	Data string `json:"data"`
}

// PublishKit is the kit made before, or nil.
func (s *Service) PublishKit(dir string) (*publish.Ready, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return nil, err
	}
	k, err := publish.Load(pr)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return publish.Write(pr, pl, k)
}

// MakeKit has an AI write the kit, or change the last one.
func (s *Service) MakeKit(ctx context.Context, dir, engine, change string, on func(agent.Event)) (*publish.Ready, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return nil, err
	}
	k, err := publish.Make(ctx, pr, pl, engine, change, on)
	if err != nil {
		return nil, err
	}
	return publish.Write(pr, pl, k)
}

// SaveKit keeps what the person changed by hand.
func (s *Service) SaveKit(dir string, k publish.Kit) (*publish.Ready, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return nil, err
	}
	return publish.Write(pr, pl, k)
}

// Thumbnails are the ones made before, drawn again if they were edited.
func (s *Service) Thumbnails(ctx context.Context, dir string) ([]Thumb, error) {
	pr, _, err := load(dir)
	if err != nil {
		return nil, err
	}
	made, err := publish.Made(ctx, pr)
	if err != nil {
		return nil, err
	}
	return withData(made)
}

// MakeThumbnails makes three new ones.
func (s *Service) MakeThumbnails(ctx context.Context, dir string, o publish.ThumbOptions, on func(agent.Event)) ([]Thumb, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return nil, err
	}
	made, err := publish.Thumbnails(ctx, pr, pl, o, on)
	if err != nil {
		return nil, err
	}
	return withData(made)
}

func withData(made []publish.Thumb) ([]Thumb, error) {
	var out []Thumb
	for _, t := range made {
		data, err := os.ReadFile(t.Picture)
		if err != nil {
			return nil, err
		}
		out = append(out, Thumb{t, "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data)})
	}
	return out, nil
}

// thumbnailOf is the video a thumbnail's project belongs to, or "".
func thumbnailOf(dir string) string {
	if !publish.IsThumbnail(dir) {
		return ""
	}
	return filepath.Dir(filepath.Dir(dir))
}
