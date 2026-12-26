// Package capture films things for a video: a website, the person's own
// project, a program, or the screen. What it makes becomes a picture or clip
// of the person's own (package media).
package capture

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Step is one thing done on a page while it is filmed.
type Step struct {
	Do     string  // wait | scroll | click | point | mark | type | press | shot
	Target string  // a CSS selector, or words that are on the page
	Text   string  // what is typed, the key, or the name of a still
	Num    float64 // seconds, or points to scroll
}

// Help is how steps are written, for people and agents.
const Help = `wait 1.5 | scroll 900 | scroll to "Pricing" | scroll to bottom | point at "Sign in" | mark "a sentence on the page" | click "Sign in" | type "me@example.com" into "E-mail" | press Enter | shot`

var (
	quoted  = `(?:"([^"]+)"|'([^']+)'|“([^”]+)”|(\S.*?))`
	typing  = regexp.MustCompile(`(?i)^type\s+` + quoted + `\s+(?:into|in|at)\s+` + quoted + `$`)
	words   = regexp.MustCompile(`(?i)^type\s+(?:"([^"]+)"|'([^']+)'|“([^”]+)”)$`)
	at      = regexp.MustCompile(`(?i)^(?:(click)(?:\s+(?:on|at))?|(point)(?:\s+(?:at|to))?|(scroll)\s+to|(mark))\s+` + quoted + `$`)
	numbers = regexp.MustCompile(`(?i)^(wait|scroll)\s+(-?[\d.]+)\s*(?:s|px|seconds?|pixels?)?$`)
	press   = regexp.MustCompile(`(?i)^press\s+(enter|escape|tab|space|down|up|left|right)$`)
	still   = regexp.MustCompile(`(?i)^(?:shot|screenshot)(?:\s+` + quoted + `)?$`)
)

func first(s []string) string {
	for _, x := range s {
		if x != "" {
			return strings.TrimSpace(x)
		}
	}
	return ""
}

// Parse reads steps, one a line or separated by semicolons.
func Parse(lines ...string) ([]Step, error) {
	var out []Step
	for _, line := range lines {
		for _, s := range split(line) {
			step, err := parse(s)
			if err != nil {
				return nil, err
			}
			out = append(out, step)
		}
	}
	if len(out) > 40 {
		return nil, fmt.Errorf("%d steps are too many for one clip: at most 40", len(out))
	}
	return out, nil
}

// split cuts at semicolons and line ends outside quotes.
func split(s string) (out []string) {
	from, in := 0, rune(0)
	for i, r := range s {
		switch {
		case in != 0:
			if r == in {
				in = 0
			}
		case r == '"':
			in = r
		case r == ';' || r == '\n':
			out = append(out, s[from:i])
			from = i + 1
		}
	}
	var full []string
	for _, x := range append(out, s[from:]) {
		if x = strings.TrimSpace(x); x != "" {
			full = append(full, x)
		}
	}
	return full
}

func parse(s string) (Step, error) {
	if m := numbers.FindStringSubmatch(s); m != nil {
		n, err := strconv.ParseFloat(m[2], 64)
		what := strings.ToLower(m[1])
		if err == nil && (what == "scroll" && n >= -20000 && n <= 20000 || n >= 0 && n <= 20) {
			return Step{Do: what, Num: n}, nil
		}
		return Step{}, fmt.Errorf("%q: wait takes at most 20 seconds, scroll at most 20000 points", s)
	}
	if m := typing.FindStringSubmatch(s); m != nil {
		return Step{Do: "type", Text: first(m[1:5]), Target: first(m[5:9])}, nil
	}
	if m := words.FindStringSubmatch(s); m != nil { // a program only: the cursor is somewhere already
		return Step{Do: "type", Text: first(m[1:])}, nil
	}
	if m := press.FindStringSubmatch(s); m != nil {
		return Step{Do: "press", Text: strings.ToLower(m[1])}, nil
	}
	if m := still.FindStringSubmatch(s); m != nil {
		return Step{Do: "shot", Text: first(m[1:])}, nil
	}
	if m := at.FindStringSubmatch(s); m != nil {
		return Step{Do: strings.ToLower(first(m[1:5])), Target: first(m[5:])}, nil
	}
	return Step{}, fmt.Errorf("%q is not a step. Steps are: %s", s, Help)
}
