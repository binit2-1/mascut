package compile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteProtectsHandEdits(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "build")
	out := NewOutput()
	out.Files["index.html"] = []byte("v1")
	if err := Write(dir, out, false); err != nil {
		t.Fatal(err)
	}
	// Rebuilding untouched output is fine.
	out.Files["index.html"] = []byte("v2")
	if err := Write(dir, out, false); err != nil {
		t.Fatal(err)
	}
	// Simulate an edit in Studio.
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("edited"), 0o644)
	out.Files["index.html"] = []byte("v3")
	var edited *EditedError
	if err := Write(dir, out, false); !errors.As(err, &edited) || edited.Files[0] != "index.html" {
		t.Fatalf("want EditedError, got %v", err)
	}
	if err := Write(dir, out, true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	if string(got) != "v3" {
		t.Fatalf("force should overwrite, got %q", got)
	}
	baks, _ := filepath.Glob(filepath.Join(root, "build.bak", "*", "index.html"))
	if len(baks) != 1 {
		t.Fatalf("expected one backup, got %v", baks)
	}
	if b, _ := os.ReadFile(baks[0]); string(b) != "edited" {
		t.Fatalf("backup should hold the edited copy, got %q", b)
	}
}
