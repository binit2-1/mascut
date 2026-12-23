package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// Report is the result of checking a rendered video.
type Report struct {
	Video        string
	Width        int
	Height       int
	Duration     float64
	LUFS, PeakDB float64
	Sheet        string   // contact sheet PNG with one frame per beat
	Problems     []string // anything outside the expected range
}

func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "video     %s\n", r.Video)
	fmt.Fprintf(&b, "size      %dx%d, %.2fs\n", r.Width, r.Height, r.Duration)
	fmt.Fprintf(&b, "loudness  %.1f LUFS integrated, %.1f dBTP peak (target -14 LUFS, peak ≤ -1)\n", r.LUFS, r.PeakDB)
	fmt.Fprintf(&b, "frames    %s\n", r.Sheet)
	if len(r.Problems) == 0 {
		b.WriteString("result    ok\n")
	}
	for _, p := range r.Problems {
		fmt.Fprintf(&b, "problem   %s\n", p)
	}
	return b.String()
}

// Check probes a render, measures loudness and extracts a frame from the
// middle of every beat into a contact sheet for a human (or agent) to look at.
func Check(pl *plan.Plan, video, outDir string) (Report, error) {
	r := Report{Video: video}
	var err error
	if r.Width, r.Height, r.Duration, err = run.Probe(video); err != nil {
		return r, err
	}
	w, h := pl.Size()
	if r.Width != w || r.Height != h {
		r.Problems = append(r.Problems, fmt.Sprintf("size is %dx%d, plan wants %dx%d", r.Width, r.Height, w, h))
	}
	if d := pl.Duration(); d > 0 && (r.Duration < d-0.25 || r.Duration > d+0.5) {
		r.Problems = append(r.Problems, fmt.Sprintf("duration %.2fs differs from plan %.2fs", r.Duration, d))
	}
	if r.LUFS, r.PeakDB, err = run.Loudness(video); err != nil {
		r.Problems = append(r.Problems, err.Error())
	} else {
		if r.LUFS < -17 || r.LUFS > -11 {
			r.Problems = append(r.Problems, fmt.Sprintf("loudness %.1f LUFS is far from -14 (run `mascut audio` on the narration)", r.LUFS))
		}
		if r.PeakDB > -0.5 {
			r.Problems = append(r.Problems, fmt.Sprintf("true peak %.1f dBTP may clip", r.PeakDB))
		}
	}

	frames := filepath.Join(outDir, "frames")
	_ = os.RemoveAll(frames)
	if err := os.MkdirAll(frames, 0o755); err != nil {
		return r, err
	}
	var inputs []string
	for i, b := range pl.Beats {
		t := b.Start + (b.End-b.Start)*0.6
		f := filepath.Join(frames, fmt.Sprintf("%02d-%s.png", i+1, b.ID))
		if err := run.FFmpeg("-ss", fmt.Sprintf("%.3f", t), "-i", video, "-frames:v", "1", "-vf", "scale=360:-1", f); err != nil {
			return r, err
		}
		inputs = append(inputs, f)
	}
	if len(inputs) > 0 {
		cols := min(len(inputs), 6)
		rows := (len(inputs) + cols - 1) / cols
		r.Sheet = filepath.Join(outDir, "contact-sheet.png")
		// A list instead of *.png, which FFmpeg cannot read on Windows.
		var list strings.Builder
		for _, f := range inputs {
			fmt.Fprintf(&list, "file '%s'\nduration 1\n", strings.ReplaceAll(filepath.Base(f), "'", `'\''`))
		}
		names := filepath.Join(frames, "list.txt")
		if err := os.WriteFile(names, []byte(list.String()), 0o644); err != nil {
			return r, err
		}
		defer os.Remove(names)
		args := []string{"-f", "concat", "-safe", "0", "-i", names,
			"-vf", fmt.Sprintf("tile=%dx%d:padding=8:color=black", cols, rows), "-frames:v", "1", r.Sheet}
		if err := run.FFmpeg(args...); err != nil {
			return r, err
		}
	}
	return r, nil
}
