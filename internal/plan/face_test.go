package plan

import (
	"os"
	"strings"
	"testing"
)

// The words of a face are written down in three places.
func TestFaceWordsAreTheSameEverywhere(t *testing.T) {
	for file, quote := range map[string]string{
		"../../gui/frontend/src/components/Inspector.tsx": "\"",
		"../../templates/skill/references/character.md":   "`",
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for field, words := range FaceWords {
			if want := quote + strings.Join(words, quote+", "+quote) + quote; !strings.Contains(strings.ReplaceAll(string(data), " (laughing)", ""), want) &&
				!strings.Contains(strings.ReplaceAll(string(data), " (the thing beside it)", ""), want) {
				t.Errorf("%s does not list the %s %v", file, field, words)
			}
		}
	}
	data, err := os.ReadFile("../../gui/frontend/src/renderer/face.ts")
	if err != nil {
		t.Fatal(err)
	}
	marks, err := os.ReadFile("../../gui/frontend/src/renderer/marks.ts")
	if err != nil {
		t.Fatal(err)
	}
	for field, words := range FaceWords {
		for _, w := range words {
			if field == "mark" {
				if w != "none" && !strings.Contains(string(marks), "has(\""+w+"\")") {
					t.Errorf("the renderer does not draw the mark %q", w)
				}
				continue
			}
			if s := string(data); !strings.Contains(s, "  "+w+": ") && !strings.Contains(s, "\""+w+"\": ") && field != "mouth" {
				t.Errorf("the renderer does not know %s %q", field, w)
			}
		}
	}
	if (&Face{Brows: "up", Mouth: "smirk"}).Check() != nil || (&Face{Gaze: "sideways"}).Check() == nil || (*Face)(nil).Check() != nil {
		t.Error("a face is checked word by word")
	}
}
