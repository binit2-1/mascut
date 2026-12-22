package pipeline

import (
	"encoding/json"
	"testing"
)

func TestDTWWordsJoinTokensAndNeverOverlap(t *testing.T) {
	var f dtwFile
	if err := json.Unmarshal([]byte(`{"transcription":[{"tokens":[{"text":"[_BEG_]","t_dtw":-1},
		{"text":" Hua","t_dtw":50},{"text":"wei","t_dtw":60},{"text":".","t_dtw":61},
		{"text":" \"Made","t_dtw":70},{"text":" -","t_dtw":80},{"text":" in","t_dtw":300}]}]}`), &f); err != nil {
		t.Fatal(err)
	}
	ws, err := dtwWords(f)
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
