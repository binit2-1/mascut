package transcript

import "testing"

func TestHindiWords(t *testing.T) {
	if Norm("क्यों?") != "क्यों" || Norm("की") == Norm("का") {
		t.Fatalf("vowel signs were lost: %q", Norm("क्यों?"))
	}
	for w, want := range map[string]bool{"है।": true, `done."`: true, "why?": true, "है": false, "and,": false, "": false} {
		if EndsSentence(w) != want {
			t.Errorf("EndsSentence(%q) = %v", w, !want)
		}
	}
}
