package main

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/wrenlyte/mascut/internal/gui"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/theme"
)

// App is bound to the frontend. Each method is a thin call into
// internal/gui, so all logic is shared with the CLI and unit-tested there.
type App struct {
	ctx context.Context
	svc *gui.Service
}

func NewApp() *App { return &App{svc: gui.New()} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) Settings() gui.Settings                          { return a.svc.Settings() }
func (a *App) SaveSettings(s gui.Settings) error               { return a.svc.SaveSettings(s) }
func (a *App) Themes() ([]gui.ThemeInfo, error)                { return a.svc.Themes() }
func (a *App) CaptionStyles() ([]theme.CaptionStyle, error)    { return a.svc.CaptionStyles() }
func (a *App) OpenProject(dir string) (gui.ProjectInfo, error) { return a.svc.OpenProject(dir) }
func (a *App) SetStyle(dir, themeID, captionID string) error {
	return a.svc.SetStyle(dir, themeID, captionID)
}
func (a *App) Lessons(dir string) (gui.LessonReview, error) { return a.svc.Lessons(dir) }
func (a *App) ApplyDecision(dir string, d gui.Decision) (string, error) {
	return a.svc.ApplyDecision(dir, d)
}

// PickProject shows a folder chooser and opens the chosen project.
func (a *App) PickProject() (gui.ProjectInfo, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Open a Mascut project (folder with plan.json)"})
	if err != nil || dir == "" {
		return gui.ProjectInfo{}, fmt.Errorf("no folder chosen")
	}
	return a.svc.OpenProject(dir)
}

// Preview builds the project and opens HyperFrames Studio in the browser.
// It runs in the background; Studio keeps running until you close it.
func (a *App) Preview(dir string) error {
	pr, err := project.Open(dir)
	if err != nil {
		return err
	}
	pl, err := pr.Plan()
	if err != nil {
		return err
	}
	if err := pipeline.Build(pr, pl, false); err != nil {
		return err
	}
	go func() {
		if err := pipeline.Preview(pr, pl, false); err != nil {
			runtime.EventsEmit(a.ctx, "error", err.Error())
		}
	}()
	return nil
}
