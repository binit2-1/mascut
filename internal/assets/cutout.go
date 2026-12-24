package assets

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// cutModel handles objects, animals and drawings as well as people, and its
// licence allows any use (rembg's own default is non-commercial only).
const cutModel = "isnet-general-use"

// Cutout removes the background of an image or video already in the library
// with a local AI model. Images become transparent PNGs, videos transparent
// VP9 WebMs. It tries every method there is and keeps the first clean result:
// a model trained on people wipes a flag or a chip away completely, and such
// an empty picture must never reach a video.
func (l *Library) Cutout(srcID string, o AddOptions) (Entry, error) {
	src, ok := l.Get(srcID)
	if !ok {
		return Entry{}, fmt.Errorf("no asset %q in the library", srcID)
	}
	in, err := filepath.Abs(l.Path(src))
	if err != nil {
		return Entry{}, err
	}
	video := src.Kind == "video" || src.Kind == "gif"
	ext := ".png"
	if video {
		ext = ".webm"
	}
	id := firstNonEmpty(o.ID, l.MakeID(srcID+"-cutout"))
	rel := filepath.Join("files", id+ext)
	out, err := filepath.Abs(filepath.Join(l.Dir, rel))
	if err != nil {
		return Entry{}, err
	}
	work, err := os.MkdirTemp("", "mascut-cutout-")
	if err != nil {
		return Entry{}, err
	}
	defer os.RemoveAll(work)

	type method struct {
		name string
		do   func(out string) error
	}
	var methods []method
	if hex, ok := flatBackdrop(in); ok && !video {
		// Cartoons, logos and product shots on one flat colour need no AI.
		methods = append(methods, method{"flat colour", func(out string) error {
			return run.FFmpeg("-i", in, "-vf", "colorkey="+hex+":0.12:0.06,format=rgba", "-frames:v", "1", out)
		}})
	}
	if bin := rembg(); bin != "" {
		methods = append(methods, method{"rembg", func(out string) error {
			if video {
				return rembgVideo(bin, in, out, work)
			}
			return command(bin, "i", "-m", cutModel, in, out)
		}})
	}
	methods = append(methods, method{"people model", func(out string) error {
		// The first time, this downloads the tool and its model.
		ctx, stop := context.WithTimeout(context.Background(), cutTime)
		defer stop()
		err := run.HyperframesContext(ctx, filepath.Dir(in), "remove-background", in, "-o", out, "--quality", "best")
		if ctx.Err() != nil {
			return proc.ErrSlow
		}
		return err
	}})

	var why []string
	slow := false
	for i, m := range methods {
		tmp := filepath.Join(work, fmt.Sprintf("try-%d%s", i, ext))
		err := m.do(tmp)
		var c cut
		if err == nil {
			if c, err = measureCut(tmp); err == nil {
				err = c.problem()
			}
		}
		if err != nil {
			why = append(why, m.name+": "+err.Error())
			slow = slow || errors.Is(err, proc.ErrSlow)
			continue
		}
		if video {
			err = moveFile(tmp, out)
		} else { // no empty margins, so its size on screen is its real size
			err = run.FFmpeg("-i", tmp, "-vf", fmt.Sprintf("crop=iw*%.4f:ih*%.4f:iw*%.4f:ih*%.4f", c.w, c.h, c.x, c.y), "-frames:v", "1", out)
		}
		if err != nil {
			return Entry{}, err
		}
		return l.derived(src, id, rel, "cutout", o.Tags)
	}
	if slow {
		return Entry{}, fmt.Errorf("removing the background: %w", proc.ErrSlow)
	}
	return Entry{}, errors.New("the background could not be removed cleanly: " + strings.Join(why, "; "))
}

// cutTime is how long removing one background may take.
var cutTime = 6 * time.Minute

// QuickCut reports whether the background remover is on this computer already.
func QuickCut() bool { return rembg() != "" }

// rembg finds the general background remover, also when the app was started
// from the desktop without ~/.local/bin on its path.
func rembg() string {
	if p, err := exec.LookPath("rembg"); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, ".local", "bin", "rembg")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func command(name string, args ...string) error {
	if _, msg, err := proc.Within(cutTime, name, args...); err != nil {
		return fmt.Errorf("%w: %s", err, lastLines(msg))
	}
	return nil
}

// rembgVideo cuts every frame out on its own; the model loads only once.
func rembgVideo(bin, in, out, work string) error {
	from, to := filepath.Join(work, "from"), filepath.Join(work, "to")
	for _, d := range []string{from, to} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	const fps = "15"
	if err := run.FFmpeg("-i", in, "-vf", "fps="+fps+",scale='min(640,iw)':-2", filepath.Join(from, "%04d.png")); err != nil {
		return err
	}
	if err := command(bin, "p", "-m", cutModel, from, to); err != nil {
		return err
	}
	return run.FFmpeg("-framerate", fps, "-i", filepath.Join(to, "%04d.png"),
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=yuva420p", "-c:v", "libvpx-vp9", "-crf", "24", "-b:v", "0", "-auto-alt-ref", "0", "-an", out)
}

// cut describes what is left after removing a background. x, y, w and h are
// the box around it, as shares of the picture.
type cut struct {
	visible, solid float64 // shares of the picture, worst frame
	x, y, w, h     float64
}

func (c cut) problem() error {
	switch {
	case c.visible < 0.03:
		return errors.New("nothing was left of the picture")
	case c.visible > 0.97:
		return errors.New("the background is still there")
	case c.solid < 0.6*c.visible:
		return errors.New("what is left is half see-through")
	}
	return nil
}

// CleanCut says what is wrong with a picture or clip without a background.
func CleanCut(file string) error {
	c, err := measureCut(file)
	if err != nil {
		return err
	}
	return c.problem()
}

const cutGrid = 128

func measureCut(file string) (cut, error) {
	args := []string{"-v", "error"}
	if strings.HasSuffix(file, ".webm") {
		args = append(args, "-c:v", "libvpx-vp9") // the only decoder that keeps the transparency
	}
	args = append(args, "-i", file, "-vf", fmt.Sprintf("format=rgba,alphaextract,scale=%d:%d:flags=area,format=gray", cutGrid, cutGrid), "-f", "rawvideo", "-")
	px, err := proc.Command("ffmpeg", args...).Output()
	if err != nil || len(px) < cutGrid*cutGrid {
		return cut{}, fmt.Errorf("read the cutout: %v", err)
	}
	return measure(px), nil
}

func measure(px []byte) cut {
	worst := cut{visible: 2}
	x0, y0, x1, y1 := cutGrid, cutGrid, -1, -1
	var bad, frames int
	for len(px) >= cutGrid*cutGrid {
		var visible, solid int
		for i, a := range px[:cutGrid*cutGrid] {
			if a > 40 {
				visible++
				x, y := i%cutGrid, i/cutGrid
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
			if a > 215 {
				solid++
			}
		}
		px = px[cutGrid*cutGrid:]
		c := cut{visible: float64(visible) / (cutGrid * cutGrid), solid: float64(solid) / (cutGrid * cutGrid)}
		frames++
		if c.problem() != nil {
			bad++
		}
		if c.visible < worst.visible {
			worst.visible, worst.solid = c.visible, c.solid
		}
	}
	if bad*10 <= frames && worst.problem() != nil { // one odd frame in a clip is fine
		worst.visible, worst.solid = 0.5, 0.5
	}
	if x1 >= 0 {
		x0, y0, x1, y1 = max(0, x0-1), max(0, y0-1), min(cutGrid-1, x1+1), min(cutGrid-1, y1+1)
		worst.x, worst.y = float64(x0)/cutGrid, float64(y0)/cutGrid
		worst.w, worst.h = float64(x1-x0+1)/cutGrid, float64(y1-y0+1)/cutGrid
	}
	return worst
}

func moveFile(from, to string) error {
	if os.Rename(from, to) == nil {
		return nil
	}
	data, err := os.ReadFile(from) // another disk
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
