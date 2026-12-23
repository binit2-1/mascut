package character

import (
	"slices"
	"testing"
)

// Characters made before a mood existed get it from the one it is close to.
func TestOlderCharactersGetTheNewMoods(t *testing.T) {
	c, err := Load("../../assets/characters/milo/character.json")
	if err != nil {
		t.Fatal(err)
	}
	for id, marks := range map[string][]string{"proud": {"blush", "sparkle"}, "disappointed": {"gloom", "bags"}, "crying": {"tears"}, "tired": {"weary", "tongue"}} {
		m, ok := c.Moods[id]
		if !ok || !slices.Equal(m.Marks, marks) {
			t.Errorf("%s: %v %v", id, ok, m.Marks)
		}
	}
	if c.Moods["proud"].Eyes != "open" || len(c.Moods["crying"].Draw) > 0 {
		t.Error("sparkles need open eyes, and tears are drawn once")
	}
	c.Moods["sad"] = Mood{Marks: []string{"halo"}}
	if c.Check() == nil {
		t.Error("an unknown mark has to be refused")
	}
}
