//go:build unix

package capture

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFindApp(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	dir := filepath.Join(data, "applications")
	os.MkdirAll(dir, 0o755)
	for id, text := range map[string]string{
		"org.gnome.Calculator": "Name=Calculator\nName[de]=Rechner\nExec=gnome-calculator %U\n[Desktop Action x]\nExec=evil",
		"code":                 `Name=Visual Studio Code` + "\n" + `Exec="/opt/My Code/code" --new-window %F`,
		"term":                 "Name=Console\nExec=console\nCategories=System;TerminalEmulator;",
		"btop":                 "Name=btop\nExec=btop\nTerminal=true",
		"secret":               "Name=Hidden Thing\nExec=thing\nNoDisplay=true",
		"w1":                   "Name=Write One\nExec=w1",
		"w2":                   "Name=Write Two\nExec=w2",
	} {
		os.WriteFile(filepath.Join(dir, id+".desktop"), []byte("[Desktop Entry]\nType=Application\n"+text+"\n"), 0o644)
	}
	for name, want := range map[string][]string{
		"calculator": {"gnome-calculator"}, "org.gnome.calculator": {"gnome-calculator"},
		"studio code": {"/opt/My Code/code", "--new-window"}, "GNOME Calculator": {"gnome-calculator"},
	} {
		if a, err := FindApp(name); err != nil || !slices.Equal(a.Args, want) {
			t.Errorf("%s: %q %v", name, a.Args, err)
		}
	}
	if a, _ := FindApp("Console"); !a.Terminal {
		t.Error("a terminal is not recognised")
	}
	// Nothing but the name of an installed app gets through.
	for _, name := range []string{"btop", "Hidden Thing", "sh -c 'rm x'", "/usr/bin/env", "", "evil"} {
		if a, err := FindApp(name); err == nil {
			t.Errorf("%q started %q", name, a.Args)
		}
	}
	if _, err := FindApp("write"); err == nil || !strings.Contains(err.Error(), "Write One, Write Two") {
		t.Error(err)
	}
}

// Set MASCUT_T_APP="Calculator" to open a real app and MASCUT_T_OUT to keep
// the picture. MASCUT_T_DO are its steps.
func TestARealApp(t *testing.T) {
	name, out := os.Getenv("MASCUT_T_APP"), os.Getenv("MASCUT_T_OUT")
	if name == "" {
		t.Skip("MASCUT_T_APP is not set")
	}
	a, err := FindApp(name)
	if err != nil {
		t.Fatal(err)
	}
	steps, err := Parse(os.Getenv("MASCUT_T_DO"))
	if err != nil {
		t.Fatal(err)
	}
	for _, still := range []bool{true, false} {
		f, err := Program{App: &a, Width: 1920, Height: 1080, Steps: steps, Still: still, On: func(s string) { t.Log(s) }}.Film(t.Context(), out)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(f.Title, f.Stills, f.Clip)
	}
}
