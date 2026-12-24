package capture

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/wrenlyte/mascut/internal/run"
)

// A page that follows its own sound is filmed in time with it, however long
// the computer needs for a frame.
func TestFilmingSoundInTime(t *testing.T) {
	if _, err := run.FindChrome(); err != nil {
		t.Skip(err)
	}
	const rate = 8000
	pcm := make([]byte, rate*5*2) // five silent seconds
	var wav bytes.Buffer
	wav.WriteString("RIFF")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(36+len(pcm)))
	wav.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&wav, binary.LittleEndian, v)
	}
	wav.WriteString("data")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(len(pcm)))
	wav.Write(pcm)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/a.wav" {
			w.Header().Set("Content-Type", "audio/wav")
			http.ServeContent(w, r, "a.wav", time.Time{}, bytes.NewReader(wav.Bytes()))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<body style="background:#000"><button style="background:#000;border:0;color:#000">Play</button><script>
const a = new Audio("/a.wav"); a.preload = "auto";
document.querySelector("button").onclick = () => a.play();
(function look() { if (a.currentTime >= 1 && !a.paused) document.body.style.background = "#fff"; requestAnimationFrame(look); })();
</script>`)
	}))
	defer s.Close()
	steps, err := Parse(`click "Play"; wait 2.5`)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Web{URL: s.URL, Local: true, Width: 320, Height: 180, Steps: steps}.Film(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// The page turns white one second after the click.
	out, err := exec.Command("ffmpeg", "-nostdin", "-v", "info", "-i", f.Clip, "-vf", "negate,blackdetect=d=0.2:pix_th=0.2:pic_th=0.7", "-f", "null", "-").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	var white float64
	if _, after, ok := strings.Cut(string(out), "black_start:"); !ok {
		t.Fatal("the sound never got to one second")
	} else if _, err := fmt.Sscan(after, &white); err != nil {
		t.Fatal(err)
	}
	if took := white - f.Spots[0].At; took < 0.85 || took > 1.3 {
		t.Errorf("one second of sound took %.2f s in the clip", took)
	}
}
