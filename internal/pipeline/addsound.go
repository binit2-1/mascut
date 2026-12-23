package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/sound"
)

// AddSound puts a sound effect into the video: what is a library name
// ("boing"), a file, or a result of a search ("openverse:audio/…"). s has its
// gain, length and pause of the music; word places it after spoken words.
func AddSound(pr *project.Project, what string, s plan.Sound, at float64, word string) (plan.Ref, *plan.Plan, error) {
	return add(pr, func(pl *plan.Plan) (plan.Edit, error) {
		id, err := SoundAsset(pr, pl, what)
		s.Asset = id
		return plan.Edit{Op: "insert", Start: at, Word: word, Sound: &s}, err
	})
}

// SoundAsset makes an asset of the project from anything a sound can come from.
func SoundAsset(pr *project.Project, pl *plan.Plan, what string) (string, error) {
	switch {
	case what == "":
		return "", nil // only a pause in the music
	case isFile(what):
		return sound.File(pr.Dir, pl, what)
	case pl.Assets[what].Kind == "audio":
		return what, nil
	}
	if from, id, ok := strings.Cut(what, ":"); ok && from+":" != sound.Prefix {
		if pl.OwnOnly {
			return "", errors.New("this video uses nothing from the internet: use the library or a file of your own")
		}
		r, file, err := fetchAudio(from, id)
		if err != nil {
			return "", err
		}
		defer os.Remove(file)
		return sound.Found(pr.Dir, pl, r, file)
	}
	return sound.Into(pr.Dir, pl, what)
}

// SetMusic makes what the background music: a song of the list, a file, a
// result of a search, or "" for none. Without a gain it is made quiet enough.
func SetMusic(pr *project.Project, what string, gain float64) (*plan.Plan, float64, error) {
	_, pl, err := add(pr, func(pl *plan.Plan) (plan.Edit, error) {
		id, g := what, 0.0
		var err error
		switch from, ref, online := strings.Cut(what, ":"); {
		case what == "":
		case isFile(what):
			id, g, err = sound.FileMusic(pr.Dir, pl, what, "")
		case pl.Assets[what].Kind == "audio":
		case online && from+":" != sound.SongPrefix:
			if pl.OwnOnly {
				return plan.Edit{}, errors.New("this video uses nothing from the internet: use a song from your computer")
			}
			r, file, ferr := fetchAudio(from, ref)
			if ferr != nil {
				return plan.Edit{}, ferr
			}
			defer os.Remove(file)
			if id, g, err = sound.FileMusic(pr.Dir, pl, file, r.Title); err == nil {
				sound.Credit(pr.Dir, pl, id, r)
			}
		default:
			var s sound.Song
			id, s, err = sound.SongInto(pr.Dir, pl, what)
			g = sound.MusicGain(s.LUFS)
		}
		if gain > 0 {
			g = gain
		}
		if gain = g; g > 0 {
			pl.Audio.MusicGain = &gain
		}
		v, _ := json.Marshal(id)
		return plan.Edit{Op: "mix", Field: "music", Value: v}, err
	})
	return pl, gain, err
}

// fetchAudio downloads a result of a search into a temporary file.
func fetchAudio(from, id string) (assets.Result, string, error) {
	p, err := assets.ProviderByName(from)
	if err != nil {
		return assets.Result{}, "", err
	}
	r, err := p.Get(id)
	if err != nil {
		return r, "", err
	}
	if r.Kind != "audio" || !assets.AnyVideo(r.License) {
		return r, "", fmt.Errorf("%s is not a sound that may be used in any video (%s)", r.Title, r.License)
	}
	file, err := assets.Fetch(r)
	return r, file, err
}

func add(pr *project.Project, make func(*plan.Plan) (plan.Edit, error)) (ref plan.Ref, pl *plan.Plan, err error) {
	err = pr.WithPlanLock(func() error {
		if pl, err = pr.Plan(); err != nil {
			return err
		}
		e, err := make(pl)
		if err != nil {
			return err
		}
		edits, err := PlaceSounds(pr, pl, []plan.Edit{e})
		if err != nil {
			return err
		}
		refs, err := pl.ApplyAll(edits)
		if err != nil {
			return err
		}
		if len(refs) > 0 {
			ref = refs[0]
		}
		return Commit(pr, pl)
	})
	return ref, pl, err
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}
