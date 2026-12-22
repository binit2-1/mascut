package assets

import (
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/plan"
)

// ForProject opens the project's own library. It knows the ids the plan
// already uses, so a new file never takes one of them.
func ForProject(dir string, pl *plan.Plan) (*Library, error) {
	library, err := Open(filepath.Join(dir, "media"))
	if err != nil {
		return nil, err
	}
	for id, a := range pl.Assets {
		if _, exists := library.Entries[id]; !exists {
			library.Entries[id] = Entry{ID: id, Asset: a}
		}
	}
	return library, nil
}

// Keep lists a file of the project's library in the plan.
func Keep(pl *plan.Plan, e Entry) {
	if pl.Assets == nil {
		pl.Assets = make(map[string]plan.Asset)
	}
	a := e.Asset
	a.File = filepath.ToSlash(filepath.Join("media", a.File))
	pl.Assets[e.ID] = a
}
