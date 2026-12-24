package draft

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/validate"
)

// Without Giphy the AI planned GIFs all the same: 8 of 30 pictures were found.
func TestTheAIIsToldWhichSourcesAreMissing(t *testing.T) {
	gifs := []validate.Issue{{Msg: "only 0 moving memes or GIF stickers: at least 3 are needed"}, {Msg: "something else"}}
	t.Setenv("GIPHY_API_KEY", "")
	t.Setenv("UNSPLASH_ACCESS_KEY", "")
	if r := (Options{}).rules(); !strings.Contains(r, "Giphy is not connected") || !strings.Contains(r, "Unsplash is not connected") {
		t.Error("the rules do not say what is missing")
	}
	if got := possible(append([]validate.Issue{}, gifs...)); len(got) != 1 || got[0].Msg != "something else" {
		t.Errorf("GIFs are asked for although there are none: %v", got)
	}
	if r := (Options{OwnOnly: true}).rules(); strings.Contains(r, "Giphy is not connected") {
		t.Error("own material needs no Giphy")
	}
	t.Setenv("GIPHY_API_KEY", "x")
	t.Setenv("UNSPLASH_ACCESS_KEY", "x")
	if r := (Options{}).rules(); r != boardRules {
		t.Error("with both keys nothing changes")
	}
	if got := possible(gifs); len(got) != 2 {
		t.Errorf("with Giphy the rule stays: %v", got)
	}
}
