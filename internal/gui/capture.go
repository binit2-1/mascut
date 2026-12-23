package gui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/capture"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
)

// Recording is what a person wants filmed for a video.
type Recording struct {
	What    string  `json:"what"` // web | project | app | screen
	URL     string  `json:"url"`
	Mine    bool    `json:"mine"` // the website is the person's own
	Folder  string  `json:"folder"`
	Run     string  `json:"run"`
	Steps   string  `json:"steps"`
	Still   bool    `json:"still"`
	Seconds float64 `json:"seconds"`
	Format  string  `json:"format"`
}

// RecordWays says what this computer can film.
type RecordWays struct {
	Steps  string `json:"steps"`  // how steps are written
	Hidden string `json:"hidden"` // why programs cannot be filmed on their own, or empty
	Asks   bool   `json:"asks"`   // the system lets the person choose a window
}

// RecordWays says what this computer can film.
func (s *Service) RecordWays() RecordWays {
	w := RecordWays{Steps: capture.Help, Asks: capture.Asks()}
	if err := capture.Hidden(); err != nil {
		w.Hidden = err.Error()
	}
	return w
}

// Record films something and returns the files, which are then used like any
// others of the person.
func (s *Service) Record(ctx context.Context, r Recording, on func(string)) ([]string, error) {
	steps, err := capture.Parse(r.Steps)
	if err != nil {
		return nil, err
	}
	size, err := plan.LookupFormat(r.Format)
	if err != nil {
		if size, err = plan.LookupFormat("landscape"); err != nil {
			return nil, err
		}
	}
	work, err := os.MkdirTemp("", "mascut-record-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	web := capture.Web{URL: strings.TrimSpace(r.URL), Width: size.Width, Height: size.Height, Steps: steps, Still: r.Still, On: on}
	var f *capture.Film
	switch r.What {
	case "web":
		if web.URL == "" {
			return nil, errors.New("which website? Paste its address")
		}
		web.Local = capture.OnThisComputer(web.URL)
		f, err = web.Film(ctx, work)
	case "project":
		if r.Folder == "" && web.URL == "" {
			return nil, errors.New("choose the folder of your project")
		}
		url, stop, e := capture.Project{Dir: r.Folder, Run: strings.TrimSpace(r.Run), Open: web.URL, On: on}.Start(ctx)
		if e != nil {
			return nil, e
		}
		defer stop()
		web.URL, web.Local = url, true
		f, err = web.Film(ctx, work)
	case "app":
		if strings.TrimSpace(r.Run) == "" {
			return nil, errors.New("which program? Write the command that starts it")
		}
		f, err = capture.Program{Run: strings.TrimSpace(r.Run), Dir: r.Folder, Width: size.Width, Height: size.Height, Steps: steps, Seconds: r.Seconds, Still: r.Still, On: on}.Film(ctx, work)
	case "screen":
		f, err = capture.Screen{Seconds: r.Seconds, Still: r.Still, On: on}.Film(ctx, work)
	default:
		return nil, fmt.Errorf("%q cannot be filmed", r.What)
	}
	if ctx.Err() != nil {
		return nil, errors.New("stopped")
	}
	if err != nil {
		return nil, err
	}
	files, err := f.Keep(filepath.Join(assets.DefaultDir(), "recordings"), f.Title)
	if err != nil {
		return nil, err
	}
	if r.What == "web" && !r.Mine && !web.Local {
		page := web.URL
		if !strings.Contains(page, "://") {
			page = "https://" + page
		}
		for _, file := range files {
			if err := media.Filmed(file, page); err != nil {
				return nil, err
			}
		}
	}
	return files, nil
}
