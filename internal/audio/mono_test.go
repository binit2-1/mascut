package audio

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMonoDoesNotCancelTheVoice(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	for name, c := range map[string]struct{ filter, want string }{
		"same":  {"pan=stereo|c0=c0|c1=c0", "aformat=channel_layouts=mono"},
		"late":  {"pan=stereo|c0=c0|c1=0.8*c0,adelay=0S|17S", "pan=mono|c0=c0"},
		"right": {"pan=stereo|c0=0*c0|c1=c0", "pan=mono|c0=c1"},
		"mono":  {"anull", "aformat=channel_layouts=mono"},
	} {
		f := filepath.Join(dir, name+".wav")
		if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=f=1400:r=48000:d=1", "-af", c.filter, f).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if got := Mono(f); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}
