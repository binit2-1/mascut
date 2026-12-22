package pipeline

import "testing"

func TestDTWWordsJoinTokensAndNeverOverlap(t *testing.T) {
	ws, err := dtwWords([]byte(`{"transcription":[{"tokens":[{"text":"[_BEG_]","t_dtw":-1},
		{"text":" Hua","t_dtw":50},{"text":"wei","t_dtw":60},{"text":".","t_dtw":61},
		{"text":" \"Made","t_dtw":70},{"text":" -","t_dtw":80},{"text":" in","t_dtw":300}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 3 || ws[0].Text != "Huawei." || ws[1].Text != "Made" {
		t.Fatalf("words %+v", ws)
	}
	if ws[0].Start != 0.36 || ws[0].End != ws[1].Start || ws[1].End >= ws[2].Start {
		t.Fatalf("times %+v", ws)
	}
}

func TestHindiLettersCutBetweenTokensSurvive(t *testing.T) {
	word := " कुछ"
	cut := len(" क") + 1 // in the middle of a letter
	ws, err := dtwWords([]byte(`{"transcription":[{"tokens":[{"text":"` + word[:cut] + `","t_dtw":50},{"text":"` + word[cut:] + `","t_dtw":60}]}]}`))
	if err != nil || len(ws) != 1 || ws[0].Text != "कुछ" {
		t.Fatalf("%+v %v", ws, err)
	}
}

func TestPhraseSaidTwiceByWhisperIsDropped(t *testing.T) {
	ws, err := dtwWords([]byte(`{"transcription":[{"tokens":[{"text":" so","t_dtw":100},
		{"text":" it","t_dtw":160},{"text":" is","t_dtw":160},{"text":" that","t_dtw":160},{"text":" they","t_dtw":160},{"text":" laughed","t_dtw":161},
		{"text":" it","t_dtw":190},{"text":" is","t_dtw":210},{"text":" that","t_dtw":230},{"text":" they","t_dtw":250},{"text":" laughed","t_dtw":280}]}]}`))
	if err != nil || len(ws) != 6 || ws[1].Start != 1.76 {
		t.Fatalf("%+v %v", ws, err)
	}
}
