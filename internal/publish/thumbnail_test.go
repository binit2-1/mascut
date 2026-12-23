package publish

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestNothingOverlapsInALayout(t *testing.T) {
	for _, wide := range []bool{true, false} {
		for _, figure := range []bool{true, false} {
			for i, l := range layouts(wide, figure) {
				zones := []zone{l.words, l.figure, l.picture}
				for a, x := range zones {
					if x.x < 0 || x.y < 0 || x.x+x.w > 100 || x.y+x.h > 100 {
						t.Errorf("wide %v, character %v, %d: outside of the frame: %v", wide, figure, i, x)
					}
					for _, y := range zones[a+1:] {
						if x.w > 0 && y.w > 0 && x.x < y.x+y.w && y.x < x.x+x.w && x.y < y.y+y.h && y.y < x.y+x.h {
							t.Errorf("wide %v, character %v, %d: %v covers %v", wide, figure, i, x, y)
						}
					}
				}
			}
		}
	}
}

func TestIdeasAreMended(t *testing.T) {
	pl := &plan.Plan{Assets: map[string]plan.Asset{"photo": {Kind: "image"}, "song": {Kind: "audio"}}}
	list := []Idea{{Words: " It said no ", Mood: "neutral", Picture: "@photo", Colour: "pink", Face: &plan.Face{Brows: "up", Eyes: "huge"}},
		{Words: "$412 on pizza", Mood: "angry", Picture: "song", Colour: "red"}, {Words: "WHY?", Mood: "worried"}}
	if err := checkIdeas(list, pl); err != nil {
		t.Fatal(err)
	}
	if x := list[0]; x.Words != "It said no" || x.Mood != "surprised" || x.Picture != "photo" || x.Colour != "blue" || x.Face.Brows != "up" || x.Face.Eyes != "" {
		t.Errorf("%+v", x)
	}
	if list[1].Picture != "" {
		t.Error("a song is no picture")
	}
	list[2].Words = "this is a whole sentence about pizza"
	if checkIdeas(list, pl) == nil || checkIdeas(list[:2], pl) == nil {
		t.Error("too many words, or too few thumbnails, pass")
	}
}
