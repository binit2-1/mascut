package capture

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// App is a program with a window that is installed on this computer.
type App struct {
	Name     string
	Args     []string // how it is started, without a shell
	Terminal bool     // what is typed into it are commands
}

// appDirs are where Linux keeps the menu entries of its programs.
func appDirs() []string {
	home, _ := os.UserHomeDir()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	shared := os.Getenv("XDG_DATA_DIRS")
	if shared == "" {
		shared = "/usr/local/share:/usr/share"
	}
	dirs := append([]string{data}, filepath.SplitList(shared)...)
	dirs = append(dirs, filepath.Join(data, "flatpak/exports/share"), "/var/lib/flatpak/exports/share", "/var/lib/snapd/desktop")
	for i, d := range dirs {
		dirs[i] = filepath.Join(d, "applications")
	}
	return dirs
}

// FindApp looks for a program by the name in the system's menu. An AI may name
// one, but it cannot say how it is started, so it cannot run a command here.
func FindApp(name string) (App, error) {
	want := strings.ToLower(strings.TrimSpace(name))
	if want == "" {
		return App{}, fmt.Errorf("which app?")
	}
	seen := map[string]bool{}
	var close []App
	for _, dir := range appDirs() {
		files, _ := filepath.Glob(filepath.Join(dir, "*.desktop"))
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), ".desktop")
			if seen[id] { // the person's own entry comes before the system's
				continue
			}
			seen[id] = true
			a, ok := readApp(f)
			if !ok {
				continue
			}
			short := id[strings.LastIndex(id, ".")+1:] // org.gnome.Calculator
			if n := strings.ToLower(a.Name); n == want || strings.ToLower(id) == want || strings.ToLower(short) == want {
				return a, nil
			} else if strings.Contains(n, want) || len(n) > 3 && strings.HasSuffix(want, " "+n) {
				close = append(close, a)
			}
		}
	}
	if len(close) == 1 {
		return close[0], nil
	}
	if len(close) > 1 {
		var names []string
		for _, a := range close {
			names = append(names, a.Name)
		}
		slices.Sort(names)
		names = slices.Compact(names)
		return App{}, fmt.Errorf("several apps fit %q: %s. Use the full name of one", name, strings.Join(names[:min(len(names), 8)], ", "))
	}
	return App{}, fmt.Errorf("no app called %q is installed on this computer", name)
}

func readApp(file string) (App, bool) {
	f, err := os.Open(file)
	if err != nil {
		return App{}, false
	}
	defer f.Close()
	keys, in := map[string]string{}, false
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			in = line == "[Desktop Entry]"
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && in {
			keys[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	a := App{Name: keys["Name"], Args: execArgs(keys["Exec"])}
	for _, c := range strings.Split(keys["Categories"], ";") {
		a.Terminal = a.Terminal || c == "TerminalEmulator"
	}
	// Without a window of its own there is nothing to take a picture of.
	ok := keys["Type"] == "Application" && a.Name != "" && len(a.Args) > 0 && keys["Hidden"] != "true" && keys["NoDisplay"] != "true" && keys["Terminal"] != "true"
	return a, ok
}

// execArgs reads the Exec line of a menu entry: quotes, and no file to open.
func execArgs(s string) []string {
	s = strings.ReplaceAll(s, `\\`, `\`) // the file's own escape comes first
	var out []string
	var word strings.Builder
	open, quoted := false, false
	end := func() {
		w := word.String()
		word.Reset()
		if open && (len(w) != 2 || w[0] != '%' || w[1] == '%') {
			if w = strings.ReplaceAll(w, "%%", "%"); w != "@@" && w != "@@u" { // Flatpak's marks around files
				out = append(out, w)
			}
		}
		open = false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quoted && c == '\\' && i+1 < len(s):
			i++
			word.WriteByte(s[i])
		case c == '"':
			quoted, open = !quoted, true
		case c == ' ' && !quoted:
			end()
		default:
			word.WriteByte(c)
			open = true
		}
	}
	end()
	return out
}
