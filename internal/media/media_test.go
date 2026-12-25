package media

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

func build(t *testing.T, args ...string) string {
	t.Helper()
	out := args[len(args)-1]
	if err := run.FFmpeg(args...); err != nil {
		t.Fatal(err)
	}
	return out
}

func write(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFiles(t *testing.T) {
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	src, dir := t.TempDir(), t.TempDir()
	in := func(name string) string { return filepath.Join(src, name) }
	build(t, "-f", "lavfi", "-i", "testsrc=s=320x640:d=1", "-frames:v", "1", in("Login Page.png"))
	build(t, "-f", "lavfi", "-i", "testsrc=s=320x640:d=1", "-frames:v", "1", in("scan.bmp"))
	build(t, "-f", "lavfi", "-i", "color=red:s=4400x1100", "-frames:v", "1", in("huge.jpg"))
	build(t, "-f", "lavfi", "-i", "color=red@0.0:s=200x200,format=rgba,drawbox=x=50:y=50:w=60:h=60:color=blue@1:t=fill:replace=1", "-frames:v", "1", in("sticker.png"))
	build(t, "-f", "lavfi", "-i", "testsrc=s=320x180:d=2", in("clip.mp4"))
	// A clip filmed upright. FFmpeg before 6, as on Ubuntu 22.04, says it another way.
	if run.FFmpeg("-display_rotation", "90", "-i", in("clip.mp4"), "-c", "copy", in("phone.mov")) != nil {
		build(t, "-i", in("clip.mp4"), "-c", "copy", "-metadata:s:v:0", "rotate=90", in("phone.mov"))
	}
	write(t, in("broken.mp4"), "this is no video")
	write(t, in("empty.png"), "")
	write(t, in("notes.txt"), "hello")
	if err := os.MkdirAll(in(".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, in(".hidden/secret.png"), "x")

	pl := &plan.Plan{}
	added, skipped, err := Add(dir, pl, []string{src, in("notes.txt"), in("gone.png")}, Options{Own: true})
	if err != nil {
		t.Fatal(err)
	}
	var why []string
	for _, s := range skipped {
		why = append(why, s.Name)
	}
	slices.Sort(why)
	if !slices.Equal(why, []string{"broken.mp4", "empty.png", "gone.png", "notes.txt"}) {
		t.Errorf("left out %v", skipped)
	}
	if len(added) != 6 {
		t.Fatalf("added %d files, want 6: %s", len(added), added.Text())
	}
	l, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range l {
		a, ok := pl.Assets[f.ID]
		if !ok || a.Outside() || !a.Verified() || !strings.HasPrefix(f.ID, "my-") {
			t.Errorf("%s: %+v", f.ID, a)
		}
		if _, err := os.Stat(filepath.Join(dir, a.File)); err != nil {
			t.Error(err)
		}
	}
	if f := l.Find("Login Page.png"); f == nil || f.ID != "my-login-page" || f.Height != 640 || f.Clear {
		t.Errorf("%+v", f)
	}
	if f := l.Find("huge.jpg"); f.Width != widest {
		t.Errorf("a huge picture stayed %d wide", f.Width)
	}
	if f := l.Find("sticker.png"); !f.Clear {
		t.Error("a picture without a background was not noticed")
	}
	if f := l.Find("phone.mov"); f.Width != 180 || f.Height != 320 || f.Kind != "video" || f.Duration < 1.9 {
		t.Errorf("an upright recording: %+v", f)
	}

	again, _, err := Add(dir, pl, []string{in("clip.mp4")}, Options{Own: true})
	if after, _ := Load(dir); err != nil || len(again) != 1 || len(after) != 6 {
		t.Errorf("the same file was added twice: %d files", len(after))
	}
}

func TestLook(t *testing.T) {
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	src, dir := t.TempDir(), t.TempDir()
	pic := build(t, "-f", "lavfi", "-i", "testsrc=s=320x240:d=1", "-frames:v", "1", filepath.Join(src, "a.png"))
	clip := build(t, "-f", "lavfi", "-i", "testsrc=s=320x180:d=4", filepath.Join(src, "b.mp4"))
	secret := build(t, "-f", "lavfi", "-i", "color=red:s=320x240", "-frames:v", "1", filepath.Join(src, "secret.png"))
	pl := &plan.Plan{}
	if _, _, err := Add(dir, pl, []string{pic, clip}, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Add(dir, pl, []string{secret}, Options{Hidden: true}); err != nil {
		t.Fatal(err)
	}
	asked := 0
	old := ask
	defer func() { ask = old }()
	ask = func(_ context.Context, r agent.Request, _ func(agent.Event)) (string, error) {
		asked++
		if len(r.Images) != 2 || strings.Contains(r.Prompt, "secret") {
			t.Errorf("a hidden file was sent: %v", r.Images)
		}
		return `{"files":{"my-a.jpg":{"shows":"a test card","parts":[{"shows":"the clock","x":50,"y":120},{"shows":"a bar","x":10,"y":20,"closer":90}]},
			"@my-b":{"shows":"a moving card","moments":[{"from":1,"to":9,"shows":"it counts"},{"from":7,"to":9,"shows":"after the end"}]}}}`, nil
	}
	if err := Look(context.Background(), "claude", dir, pl, nil); err != nil {
		t.Fatal(err)
	}
	l, _ := Load(dir)
	a, b := l.Find("a.png"), l.Find("b.mp4")
	if a.Shows != "a test card" || len(a.Parts) != 1 || a.Parts[0].Closer != 6 {
		t.Errorf("%+v", a.Note)
	}
	if len(b.Moments) != 1 || b.Moments[0].To != 4 {
		t.Errorf("%+v", b.Note)
	}
	if err := Look(context.Background(), "claude", dir, pl, nil); err != nil || asked != 1 {
		t.Errorf("looked %d times", asked)
	}
	// Another video with the same file: nobody has to look again.
	other := t.TempDir()
	added, _, err := Add(other, &plan.Plan{}, []string{pic}, Options{})
	if err != nil || added[0].Shows != "a test card" {
		t.Errorf("the note was forgotten: %+v", added)
	}
}

func TestLookFails(t *testing.T) {
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	src, dir := t.TempDir(), t.TempDir()
	pic := build(t, "-f", "lavfi", "-i", "testsrc=s=320x240:d=1", "-frames:v", "1", filepath.Join(src, "a.png"))
	pl := &plan.Plan{}
	if _, _, err := Add(dir, pl, []string{pic}, Options{}); err != nil {
		t.Fatal(err)
	}
	old := ask
	defer func() { ask = old }()
	ask = func(context.Context, agent.Request, func(agent.Event)) (string, error) {
		return "", errors.New("signed out")
	}
	if err := Look(context.Background(), "claude", dir, pl, nil); err == nil || !strings.Contains(err.Error(), "signed out") {
		t.Errorf("got %v", err)
	}
	if l, _ := Load(dir); len(l) != 1 || !strings.Contains(l.Text(), "go by its name") {
		t.Error("the file was lost")
	}
}

func TestABrokenDrawingIsLeftOut(t *testing.T) {
	dir := t.TempDir()
	for name, c := range map[string]struct {
		text string
		good bool
	}{
		"good.svg":  {`<?xml version="1.0" encoding="iso-8859-1"?><!DOCTYPE svg><svg xmlns="http://www.w3.org/2000/svg"><g>&nbsp;</g></svg>`, true},
		"half.svg":  {`<svg xmlns="http://www.w3.org/2000/svg"><rect`, false},
		"page.svg":  {`<html><body/></html>`, false},
		"words.svg": {`hello`, false},
	} {
		path := filepath.Join(dir, name)
		os.WriteFile(path, []byte(c.text), 0o644)
		if whole(path) != c.good {
			t.Errorf("%s: whole is %v", name, !c.good)
		}
	}
}
