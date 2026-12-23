package draft

import (
	"context"
	"os"
	"sync"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

// Need is a picture, clip or sticker to find.
type Need = need

// MediaHelp tells an AI how to ask for one.
const MediaHelp = mediaHelp

// OwnMediaHelp is for a video that uses nothing from the internet.
const OwnMediaHelp = ownMedia

// Find gets a few new pictures for a video that is already made, the way a
// draft does. It returns their entries by key; the plan is not touched. What
// nobody could find is not in the result.
func Find(ctx context.Context, pr *project.Project, pl *plan.Plan, engine string, needs []*Need, on func(agent.Event)) (map[string]assets.Entry, error) {
	lib, err := assets.Open(assets.DefaultDir())
	if err != nil {
		return nil, err
	}
	spec, err := plan.LookupFormat(pl.Format)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(pr.Path(".mascut"), 0o755); err != nil {
		return nil, err
	}
	d := &job{o: Options{Engine: engine, Dir: pr.Dir, On: on}, pr: pr, pl: pl, lib: lib, spec: spec,
		pages: &sync.Mutex{}, slug: slugOf(pl.Title), needs: needs, board: &board{}, single: true}
	if d.work, err = os.MkdirTemp("", "mascut-find-"); err != nil {
		return nil, err
	}
	defer os.RemoveAll(d.work)
	defer func() {
		if d.log != nil {
			d.log.Close()
		}
	}()
	if err := d.collect(ctx); err != nil {
		return nil, err
	}
	found := map[string]assets.Entry{}
	for _, n := range needs {
		if e, ok := lib.Get(n.Asset); ok {
			e.File = lib.Path(e)
			found[n.Key] = e
		}
	}
	return found, nil
}
