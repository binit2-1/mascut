package run

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAVideoLeadsBackToItsProjectWithoutNamingIt(t *testing.T) {
	conf := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", conf)
	t.Setenv("AppData", conf)
	project := filepath.Join(t.TempDir(), "somebody", "my-video")
	args := strings.Join(ffmpegArgs(ExportJob{Project: project, Out: "o.mp4", Width: 64, Height: 64, FPS: 30, Duration: 1}), " ")
	if strings.Contains(args, "somebody") || !strings.Contains(args, "comment="+projectTag) {
		t.Fatalf("the video may not say where it was made: %s", args)
	}
	id := videoID(project)
	if id == "" || id != videoID(project) || id == videoID(project+"-2") {
		t.Error("every project has one number of its own")
	}
	tagged := func(comment string) string {
		out := filepath.Join(t.TempDir(), "v.mp4")
		if err := FFmpeg("-f", "lavfi", "-i", "color=black:s=64x64:d=0.2", "-metadata", "comment="+comment, out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for comment, want := range map[string]string{projectTag + id: project, projectTag + project: project, projectTag + "0123456789abcdef": ""} {
		if dir, made := ProjectOf(tagged(comment)); dir != want || !made {
			t.Errorf("%s leads to %q, %v", comment, dir, made)
		}
	}
	if _, made := ProjectOf(tagged("hello")); made {
		t.Error("that video is not from Mascut")
	}
}
