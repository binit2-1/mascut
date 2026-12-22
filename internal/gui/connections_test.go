package gui

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeysStayOnTheGoSide(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "")
	s := &Service{SettingsPath: filepath.Join(t.TempDir(), "gui.json")}
	cs, err := s.SaveKey("sarvam", "sekrit")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(cs)
	if strings.Contains(string(b), "sekrit") || !strings.Contains(string(b), `"id":"sarvam"`) {
		t.Fatalf("sent to the page: %s", b)
	}
	saved, _ := os.ReadFile(filepath.Join(filepath.Dir(s.SettingsPath), ".env"))
	if string(saved) != "SARVAM_API_KEY=sekrit\n" {
		t.Fatalf("file %q", saved)
	}
	if _, err := s.SaveKey("PATH", "x"); err == nil {
		t.Fatal("only known services may be set")
	}
	if _, err := s.SaveKey("sarvam", ""); err != nil || os.Getenv("SARVAM_API_KEY") != "" {
		t.Fatal("the key should be gone")
	}
	if _, err := s.CheckKey(context.Background(), "sarvam"); err == nil {
		t.Fatal("no key to check")
	}
}
