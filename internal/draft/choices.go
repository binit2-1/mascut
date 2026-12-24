package draft

import (
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/run"
)

// Tile puts pictures next to each other, lettered A, B, C… Moving ones show
// four moments, because a GIF's first frame rarely tells what happens in it.
func Tile(files []string, out string) error {
	var frames, labels []string
	for i, file := range files {
		f := fmt.Sprintf("%s-t%d.png", strings.TrimSuffix(out, ".png"), i)
		in := []string{"-i", file}
		if strings.EqualFold(filepath.Ext(file), ".webm") {
			in = []string{"-c:v", "libvpx-vp9", "-i", file}
		}
		// Every tile gets the same size, so the letters stay easy to match.
		// On a middle grey both a black and a white logo can be read.
		vf := "format=rgba,split[p][q];[p]drawbox=w=iw:h=ih:color=0x9aa0ad:t=fill:replace=1[grey];[grey][q]overlay=format=auto,format=rgb24,"
		if d := seconds(file); d > 0.4 {
			vf += fmt.Sprintf("fps=%f,scale=240:180:force_original_aspect_ratio=decrease,pad=240:180:(ow-iw)/2:(oh-ih)/2:color=gray,tile=2x2", 4.2/d)
		} else {
			vf += "scale=480:360:force_original_aspect_ratio=decrease,pad=480:360:(ow-iw)/2:(oh-ih)/2:color=gray"
		}
		if err := run.FFmpeg(append(in, "-vf", vf, "-frames:v", "1", f)...); err != nil {
			return err
		}
		frames, labels = append(frames, f), append(labels, string(rune('A'+i)))
	}
	return pipeline.Sheet(frames, labels, min(3, len(frames)), out)
}

// seconds is how long a moving picture runs; 0 for a still.
func seconds(file string) float64 {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".gif", ".mp4", ".webm", ".mov":
	default:
		return 0
	}
	out, err := run.Output("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", file)
	if err != nil {
		return 0
	}
	d, _ := strconv.ParseFloat(strings.TrimSpace(out), 64)
	return d
}

var cutTime = regexp.MustCompile(`pts_time:([0-9.]+)`)

// firstCut is where a GIF jumps to another scene, at most limit. Removing a
// background goes wrong after such a jump.
func firstCut(file string, limit float64) float64 {
	out, _ := run.Output("ffmpeg", "-hide_banner", "-t", fmt.Sprint(limit), "-i", file,
		"-vf", "select='gt(scene,0.2)',showinfo", "-an", "-f", "null", "-")
	for _, m := range cutTime.FindAllStringSubmatch(out, -1) {
		if t, err := strconv.ParseFloat(m[1], 64); err == nil && t >= 0.6 {
			return min(limit, t-0.05)
		}
	}
	return limit
}

// FindMemes searches GIFs and transparent stickers for q and writes the
// choices to one lettered sheet, for an agent to look at.
func FindMemes(q, dir, out string, n int) ([]assets.Result, error) {
	p, err := assets.ProviderByName("giphy")
	if err != nil {
		return nil, err
	}
	var found []assets.Result
	var files []string
	for _, kind := range []string{"gif", "sticker"} {
		rs, err := p.Search(q, kind, n)
		if err != nil {
			return nil, err
		}
		for i, r := range rs {
			f := filepath.Join(dir, fmt.Sprintf("%s-%d%s", kind, i, r.Ext()))
			if r.Download(f) == nil {
				found, files = append(found, r), append(files, f)
			}
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("nothing found for %q: search for the meme's own name", q)
	}
	return found, Tile(files, out)
}

// online waits a little for the internet to come back. Without this check a
// dropped connection looked like "no pictures exist" and gave a video that
// was only words.
func online() bool {
	c := http.Client{Timeout: 6 * time.Second}
	for i := range 6 {
		if i > 0 {
			time.Sleep(10 * time.Second)
		}
		for _, u := range []string{"https://commons.wikimedia.org/robots.txt", "https://api.giphy.com/"} {
			if resp, err := c.Head(u); err == nil {
				resp.Body.Close()
				return true
			}
		}
	}
	return false
}
