package pipeline

import (
	"errors"
	"math"
	"slices"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/sound"
)

// clickGain keeps the clicks under the voice.
const clickGain = 0.22

// ClickSounds puts the sound of a mouse click on every click that is seen in
// the recordings of a video, and returns how many it added. Clicks that have
// one already keep it.
func ClickSounds(pr *project.Project) (n int, err error) {
	err = pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		clicks := pl.Clicks()
		if len(clicks) == 0 {
			return errors.New("no recording in this video shows a click: film one with mascut capture, or Record in the app")
		}
		id, err := sound.Into(pr.Dir, pl, "mouse")
		if err != nil {
			return err
		}
		for _, c := range clicks {
			i := slices.IndexFunc(pl.Beats, func(b plan.Beat) bool { return b.ID == c.Beat })
			b := &pl.Beats[i]
			if slices.ContainsFunc(b.Sounds, func(s plan.Sound) bool { return s.Asset == id && math.Abs(s.At-c.At) < 0.12 }) {
				continue
			}
			gain := clickGain
			b.Sounds = append(b.Sounds, plan.Sound{Asset: id, At: math.Round(c.At*1000) / 1000, Gain: &gain})
			slices.SortStableFunc(b.Sounds, func(x, y plan.Sound) int { return int(math.Copysign(1, x.At-y.At)) })
			n++
		}
		if n == 0 {
			return nil
		}
		return Commit(pr, pl)
	})
	return n, err
}
