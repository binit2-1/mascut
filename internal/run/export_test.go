package run

import (
	"strings"
	"testing"
)

func TestFFmpegArgs(t *testing.T) {
	j := ExportJob{FPS: 30, Duration: 9, Out: "o.mp4", Narration: "n.wav",
		Clips: []AudioClip{{File: "c.mp4", At: 6, From: 1, Len: 3, Volume: 0.6}}}
	got := strings.Join(ffmpegArgs(j), " ")
	for _, want := range []string{
		"-f image2pipe -framerate 30 -c:v mjpeg -i -",
		"-i n.wav", "-ss 1 -t 3 -i c.mp4",
		"[1:a]adelay=delays=0:all=1,volume=1[a0];[2:a]adelay=delays=6000:all=1,volume=0.6[a1];[a0][a1]amix=inputs=2:normalize=0:duration=longest,loudnorm=I=-14:TP=-1.5:LRA=11[aout]",
		"-preset veryfast -crf 23", "-t 9", "o.mp4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	j = ExportJob{FPS: 30, Duration: 2, Out: "o.mp4", Final: true}
	got = strings.Join(ffmpegArgs(j), " ")
	if strings.Contains(got, "filter_complex") || !strings.Contains(got, "-preset slow -crf 18") {
		t.Errorf("silent final encode: %s", got)
	}
	j.Narration = "n.wav"
	if got = strings.Join(ffmpegArgs(j), " "); !strings.Contains(got, "[1:a]adelay=delays=0:all=1,volume=1[aout]") {
		t.Errorf("single source should map straight to aout: %s", got)
	}
}

func TestFFmpegArgsMusicIsDuckedUnderVoice(t *testing.T) {
	a := strings.Join(ffmpegArgs(ExportJob{FPS: 30, Duration: 9, Narration: "n.wav", Music: "m.mp3", Out: "o.mp4"}), " ")
	for _, want := range []string{
		"-stream_loop -1 -i m.mp3 -map 0:v",
		"[1:a]asplit=2[voice][key]",
		"[2:a]volume=-17dB[bed]",
		"[bed][key]sidechaincompress=threshold=0.05:ratio=6:attack=15:release=250[mus]",
		"[a0][mus]amix=inputs=2",
	} {
		if !strings.Contains(a, want) {
			t.Errorf("missing %q in\n%s", want, a)
		}
	}
}
