package lipsync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMouthsFollowTheSound(t *testing.T) {
	// Half a second of voice, a real pause, voice again with a short stop in it.
	var loud []float64
	for i := range 100 {
		l := 0.2
		switch {
		case i >= 25 && i < 40, i == 60, i == 61:
			l = 0
		}
		loud = append(loud, l)
	}
	got := Mouths([]Sound{{0, 0.2, "D"}, {0.2, 0.9, "B"}, {0.9, 1, "A"}, {1, 1.5, "F"}, {1.5, 2, "G"}}, loud)
	at := func(t float64) (s int) {
		for _, c := range got {
			if c.T <= t+1e-9 {
				s = c.S
			}
		}
		return s
	}
	for _, c := range []struct {
		t    float64
		want int
		why  string
	}{
		{0.1, Wide, "ah"}, {0.4, Teeth, "a strong ee"}, {0.6, Closed, "a pause, whatever was heard"},
		{0.95, Closed, "m"}, {1.21, Pucker, "a stop too short to be a pause"}, {1.7, Bite, "f"},
	} {
		if s := at(c.t); s != c.want {
			t.Errorf("at %.2f (%s): shape %d, want %d", c.t, c.why, s, c.want)
		}
	}
	for i := 1; i < len(got); i++ {
		if d := got[i].T - got[i-1].T; i > 1 && d < hold-1e-3 {
			t.Errorf("a shape is held for only %.3f s", d)
		}
	}
}

func TestShortLipsThatMeetAreKept(t *testing.T) {
	got := Mouths([]Sound{{0, 0.3, "C"}, {0.3, 0.34, "A"}, {0.34, 0.7, "C"}}, nil)
	want := []Cue{{0, Open}, {0.3, Closed}, {0.367, Open}}
	if len(got) != 4 || got[2] != want[1] || got[3] != want[2] {
		t.Errorf("got %v", got)
	}
}

func TestRhubarbCanBeSwitchedOff(t *testing.T) {
	t.Setenv("MASCUT_RHUBARB", "off")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if Fetch(t.Context()) == nil || Installed() != "" {
		t.Error("it must not be fetched")
	}
	other := filepath.Join(t.TempDir(), "mine")
	t.Setenv("MASCUT_RHUBARB", other)
	if err := os.WriteFile(other, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if Installed() != other {
		t.Error("the person's own copy is used")
	}
}
