package media

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// mark is in front of the clicks in a clip's comment. They travel inside the
// file, so they are still there when it is copied, renamed or dropped.
const mark = "mascut-spots:"

// Remember writes the clicks into the clip.
func Remember(clip string, spots []plan.Spot) error {
	if len(spots) == 0 {
		return nil
	}
	data, err := json.Marshal(spots)
	if err != nil {
		return err
	}
	to := strings.TrimSuffix(clip, ".mp4") + "-spots.mp4"
	if err := run.FFmpeg("-i", clip, "-c", "copy", "-metadata", "comment="+mark+string(data), "-movflags", "+faststart", to); err != nil {
		return fmt.Errorf("keeping the clicks: %w", err)
	}
	return os.Rename(to, clip)
}

// Spots reads the clicks out of a clip that Mascut filmed. Any other file has
// none, and what does not look like clicks is ignored.
func Spots(clip string) []plan.Spot {
	said, err := run.Output("ffprobe", "-v", "error", "-show_entries", "format_tags=comment", "-of", "default=nw=1:nk=1", clip)
	if err != nil {
		return nil
	}
	data, ok := strings.CutPrefix(strings.TrimSpace(said), mark)
	var out []plan.Spot
	if !ok || json.Unmarshal([]byte(data), &out) != nil || len(out) > 200 {
		return nil
	}
	for i, s := range out {
		if s.At < 0 || s.X < 0 || s.X > 100 || s.Y < 0 || s.Y > 100 || i > 0 && s.At < out[i-1].At {
			return nil
		}
	}
	return out
}
