package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// HistoryLimit is how many earlier versions of plan.json Edit keeps.
const HistoryLimit = 50

func historyDir(pr *project.Project) string { return pr.Path(".mascut", "history") }

// Edit applies edits to the project's plan as one change: all of them or
// none. The result must still build; the plan.json it replaces is kept in
// .mascut/history so Undo can bring it back. The open editor reloads.
func Edit(pr *project.Project, edits []plan.Edit) ([]plan.Ref, *plan.Plan, error) {
	var refs []plan.Ref
	var pl *plan.Plan
	err := pr.WithPlanLock(func() error {
		var err error
		pl, err = pr.Plan()
		if err != nil {
			return err
		}
		if edits, err = PlaceSounds(pr, pl, edits); err != nil {
			return err
		}
		refs, err = pl.ApplyAll(edits)
		if err != nil {
			return err
		}
		return Commit(pr, pl)
	})
	return refs, pl, err
}

// Commit saves pl after checking it builds, keeping the old plan in history.
func Commit(pr *project.Project, pl *plan.Plan) error {
	if pl.Duration() > 0 {
		if _, _, err := StudioBundle(pr, pl); err != nil {
			return fmt.Errorf("not saved, the video would not build: %w", err)
		}
	}
	return Save(pr, pl)
}

// Save writes plan.json and keeps the version it replaces in history.
func Save(pr *project.Project, pl *plan.Plan) error {
	if old, err := os.ReadFile(pr.PlanPath()); err == nil {
		if err := pushHistory(pr, old); err != nil {
			return err
		}
	}
	return pr.Save(pl)
}

func pushHistory(pr *project.Project, data []byte) error {
	dir := historyDir(pr)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if last := history(pr); len(last) > 0 {
		if prev, err := os.ReadFile(last[len(last)-1]); err == nil && bytes.Equal(prev, data) {
			return nil
		}
	}
	name := filepath.Join(dir, time.Now().UTC().Format("20060102T150405.000000000")+".json")
	if err := os.WriteFile(name, data, 0o644); err != nil {
		return err
	}
	files := history(pr)
	for len(files) > HistoryLimit {
		_ = os.Remove(files[0])
		files = files[1:]
	}
	return nil
}

func history(pr *project.Project) []string {
	files, _ := filepath.Glob(filepath.Join(historyDir(pr), "*.json"))
	sort.Strings(files)
	return files
}

// Undo restores the plan.json from before the last Edit and forgets it.
func Undo(pr *project.Project) error {
	return pr.WithPlanLock(func() error { return undoLocked(pr) })
}

func undoLocked(pr *project.Project) error {
	files := history(pr)
	if len(files) == 0 {
		return errors.New("nothing to undo")
	}
	last := files[len(files)-1]
	pl, err := plan.Load(last)
	if err != nil {
		return err
	}
	if err := pr.Save(pl); err != nil {
		return err
	}
	return os.Remove(last)
}

// Stills renders the frames at times ts (seconds) to PNG files outs, with
// the same renderer the export uses.
func Stills(pr *project.Project, pl *plan.Plan, ts []float64, outs []string) error {
	return StillsContext(context.Background(), pr, pl, ts, outs)
}

func StillsContext(ctx context.Context, pr *project.Project, pl *plan.Plan, ts []float64, outs []string) error {
	if len(ts) != len(outs) {
		return errors.New("stills: one output per time")
	}
	out, doc, err := StudioBundle(pr, pl)
	if err != nil {
		return err
	}
	base, stop, err := Serve(out)
	if err != nil {
		return err
	}
	defer stop()
	c, err := run.StartChromeContext(ctx, doc.Width, doc.Height)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Navigate(base + "index.html"); err != nil {
		return err
	}
	if err := run.WaitReadyContext(ctx, c, 60*time.Second); err != nil {
		return err
	}
	for i, t := range ts {
		t = max(0, min(t, doc.Duration))
		if _, err := c.Eval(fmt.Sprintf("window.__mascut.seek(%.6f)", t)); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(outs[i]), 0o755); err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := c.ScreenshotPNG(&buf, nil); err != nil {
			return err
		}
		if err := os.WriteFile(outs[i], buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Sheet tiles PNG frames into one labelled contact sheet (cols wide).
func Sheet(frames []string, labels []string, cols int, out string) error {
	if len(frames) == 0 {
		return errors.New("no frames")
	}
	args := []string{}
	for _, f := range frames {
		args = append(args, "-i", f)
	}
	var fc strings.Builder
	for i := range frames {
		fmt.Fprintf(&fc, "[%d:v]scale=480:-2,drawtext=text='%s':x=8:y=8:fontsize=22:fontcolor=white:box=1:boxcolor=black@0.6:boxborderw=6[f%d];", i, labels[i], i)
	}
	rows := (len(frames) + cols - 1) / cols
	for i := range frames {
		fmt.Fprintf(&fc, "[f%d]", i)
	}
	if len(frames) == 1 {
		fc.WriteString("null[o]")
	} else {
		fmt.Fprintf(&fc, "xstack=inputs=%d:layout=%s:fill=black[o]", len(frames), grid(len(frames), cols, rows))
	}
	args = append(args, "-filter_complex", fc.String(), "-map", "[o]", "-frames:v", "1", "-y", out)
	return run.FFmpeg(args...)
}

func grid(n, cols, rows int) string {
	_ = rows
	parts := make([]string, n)
	for i := range n {
		x, y := "0", "0"
		if c := i % cols; c > 0 {
			x = strings.TrimSuffix(strings.Repeat("w0+", c), "+")
		}
		if r := i / cols; r > 0 {
			y = strings.TrimSuffix(strings.Repeat("h0+", r), "+")
		}
		parts[i] = x + "_" + y
	}
	return strings.Join(parts, "|")
}
