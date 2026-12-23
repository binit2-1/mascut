package agent

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestReadMendsSmallSlips(t *testing.T) {
	type answer struct {
		Title string      `json:"title"`
		Beats []plan.Beat `json:"beats"`
	}
	for name, s := range map[string]string{
		"clean":         `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":20}]}]}`,
		"talk around":   "Sure! Here it is:\n```json\n" + `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":20}]}]}` + "\n```\nI used {braces}.",
		"wrong kinds":   `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":"20%","outline":true,"face":"happy"}]}]}`,
		"commas":        `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":20,},],}, // done` + "\n" + `],}`,
		"cut off":       `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":20`,
		"bracket short": `{"title":"A","beats":[{"id":"b01","overlays":[{"type":"text","text":"HI","x":20}}]}`,
		"no list":       `{"title":"A","beats":{"id":"b01","overlays":{"type":"text","text":"HI","x":20}}}`,
	} {
		var a answer
		if err := Read(s, &a); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if a.Title != "A" || len(a.Beats) != 1 || a.Beats[0].ID != "b01" || len(a.Beats[0].Overlays) != 1 || a.Beats[0].Overlays[0].Text != "HI" || a.Beats[0].Overlays[0].X != 20 {
			t.Errorf("%s: %+v", name, a)
		}
	}
	var a answer
	if err := Read("{\"title\":\"two\nlines\"}", &a); err != nil || a.Title != "two\nlines" {
		t.Error(a, err)
	}
	for _, s := range []string{"", "I cannot do that.", `["a"]`} {
		if Read(s, &a) == nil {
			t.Errorf("%q is no answer", s)
		}
	}
}
