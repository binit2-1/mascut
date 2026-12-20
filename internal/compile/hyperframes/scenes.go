package hyperframes

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/compile"
	"github.com/wrenlyte/mascut/internal/plan"
)

// codeScene shows a code card. With reveal "lines" (default) the lines
// appear one by one over the first 60% of the beat; highlighted lines get an
// accent bar.
func codeScene(scope, stage string, L layout, v plan.Visual, dur float64) (css, body, js string) {
	lines := strings.Split(strings.TrimRight(v.Code, "\n"), "\n")
	hl := map[int]bool{}
	for _, n := range v.Highlight {
		hl[n] = true
	}
	// Largest font that fits the longest line (mono glyphs are ~0.6em wide).
	avail := float64(L.W - 2*L.Side - 80)
	font := L.CodeFont
	if n := longest(lines); n > 0 {
		font = max(22, min(font, int(avail/(0.6*float64(n)))))
	}
	css = stage + fmt.Sprintf(`
      %[1]s .card { width: 100%%; background: var(--bg-elevated); border: 2px solid var(--border); border-radius: 28px; overflow: hidden; text-align: left; box-shadow: 0 40px 80px rgba(0,0,0,0.45); }
      %[1]s .bar { display: flex; gap: 12px; align-items: center; padding: 22px 28px; background: var(--surface); }
      %[1]s .dot { width: 18px; height: 18px; border-radius: 50%%; }
      %[1]s .lang { margin-left: auto; font-family: var(--font-mono); font-size: 24px; color: var(--fg-muted); }
      %[1]s pre { margin: 0; padding: 30px 0; font-family: var(--font-mono); font-size: %[2]dpx; line-height: 1.55; color: var(--fg); }
      %[1]s .ln { display: block; padding: 0 36px; white-space: pre; border-left: 8px solid transparent; }
      %[1]s .ln.hl { background: color-mix(in srgb, var(--accent) 18%%, transparent); border-left-color: var(--accent); }
      %[1]s .tok-k { color: var(--accent); } %[1]s .tok-s { color: var(--success); }
      %[1]s .tok-c { color: var(--fg-muted); font-style: italic; } %[1]s .tok-n { color: var(--warning); }`, scope, font)
	var b strings.Builder
	b.WriteString(`    <div class="stage">
      <div class="card">
        <div class="bar"><span class="dot" style="background: var(--danger)"></span><span class="dot" style="background: var(--warning)"></span><span class="dot" style="background: var(--success)"></span>`)
	if v.Lang != "" {
		fmt.Fprintf(&b, `<span class="lang">%s</span>`, esc(v.Lang))
	}
	b.WriteString("</div>\n        <pre>")
	for i, ln := range lines {
		cls := "ln"
		if hl[i+1] {
			cls += " hl"
		}
		fmt.Fprintf(&b, `<span class="%s" id="ln-%d">%s</span>`, cls, i, highlight(ln))
	}
	b.WriteString("</pre>\n      </div>\n    </div>")
	body = b.String()

	var j strings.Builder
	j.WriteString(`        tl.from($(".card"), { y: 80, opacity: 0, duration: 0.3, ease: "power3.out" }, 0);` + "\n")
	if v.Reveal != "all" && len(lines) > 1 {
		step := (dur * 0.6) / float64(len(lines))
		step = min(step, 0.6)
		for i := range lines {
			fmt.Fprintf(&j, "        tl.from($(\"#ln-%d\"), { x: -30, opacity: 0, duration: 0.18, ease: \"power2.out\" }, %s);\n", i, num(0.2+step*float64(i)))
		}
	}
	return css, body, strings.TrimRight(j.String(), "\n")
}

// mediaScene shows an image, GIF, clip or screen recording from the local
// asset cache. Images get a slow push-in; video is muted unless Muted=false.
func mediaScene(in Input, scope string, L layout, b plan.Beat, out *compile.Output) (css, body, js string, err error) {
	v := b.Visual
	if in.AssetFile == nil {
		return "", "", "", fmt.Errorf("asset %q: no asset library available", v.Asset)
	}
	src, err := in.AssetFile(v.Asset)
	if err != nil {
		return "", "", "", err
	}
	rel := "assets/media/" + safeID(v.Asset) + strings.ToLower(filepath.Ext(src))
	out.Copies[rel] = src
	dur := b.End - b.Start
	css = fmt.Sprintf(`      %[1]s .frame { position: absolute; left: %[2]dpx; right: %[2]dpx; top: %[3]dpx; height: %[4]dpx; display: flex; align-items: center; justify-content: center; }
      %[1]s .media { max-width: 100%%; max-height: 100%%; object-fit: contain; border-radius: 24px; box-shadow: 0 40px 80px rgba(0,0,0,0.5); }
      %[1]s img.media { width: 100%%; height: 100%%; border-radius: 0; box-shadow: none; filter: drop-shadow(0 30px 50px rgba(0,0,0,0.5)); }`,
		scope, L.Side/2, L.StageTop, L.StageH)
	ext := strings.ToLower(filepath.Ext(src))
	isVideo := ext == ".mp4" || ext == ".webm" || ext == ".mov"
	if v.Type == "image" || !isVideo {
		body = fmt.Sprintf(`    <div class="frame"><img class="media" id="media" src="%s" alt="" /></div>`, rel)
		js = fmt.Sprintf(`        tl.from($("#media"), { scale: 0.85, opacity: 0, duration: 0.25, ease: "power3.out" }, 0);
        tl.to($("#media"), { scale: 1.06, duration: %s, ease: "none" }, 0.25);`, num(max(dur-0.25, 0.1)))
		return css, body, js, nil
	}
	muted := true
	if v.Muted != nil {
		muted = *v.Muted
	}
	audio := ` muted`
	if !muted {
		audio = ` data-has-audio="true" data-volume="0.6"`
	}
	from := 0.0
	if len(v.Trim) >= 1 {
		from = v.Trim[0]
	}
	body = fmt.Sprintf(`    <div class="frame"><video class="media" id="media" src="%s" playsinline%s data-start="0" data-duration="%s" data-media-start="%s"></video></div>`,
		rel, audio, num(dur), num(from))
	js = `        tl.from($("#media"), { scale: 0.9, opacity: 0, duration: 0.2, ease: "power3.out" }, 0);`
	return css, body, js, nil
}

func longest(lines []string) int {
	n := 0
	for _, l := range lines {
		n = max(n, len(l))
	}
	return n
}

var keywords = map[string]bool{}

func init() {
	for _, k := range strings.Fields(`fn let mut const var func function return if else for while loop match
		struct enum impl trait pub use mod import from export default class new type interface package
		async await go defer chan select switch case break continue true false nil null None True False
		def self this in of try catch throw where as static void int string bool`) {
		keywords[k] = true
	}
}

// highlight is a tiny, language-agnostic syntax colourer: comments, strings,
// numbers and common keywords. Good enough for 5-line explainer snippets.
func highlight(line string) string {
	var b strings.Builder
	i := 0
	for i < len(line) {
		c := line[i]
		switch {
		case strings.HasPrefix(line[i:], "//") || c == '#':
			fmt.Fprintf(&b, `<span class="tok-c">%s</span>`, esc(line[i:]))
			return b.String()
		case c == '"' || c == '\'' || c == '`':
			j := i + 1
			for j < len(line) && line[j] != c {
				if line[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j+1, len(line))
			fmt.Fprintf(&b, `<span class="tok-s">%s</span>`, esc(line[i:j]))
			i = j
		case isWord(c):
			j := i
			for j < len(line) && isWord(line[j]) {
				j++
			}
			w := line[i:j]
			switch {
			case keywords[w]:
				fmt.Fprintf(&b, `<span class="tok-k">%s</span>`, esc(w))
			case w[0] >= '0' && w[0] <= '9':
				fmt.Fprintf(&b, `<span class="tok-n">%s</span>`, esc(w))
			default:
				b.WriteString(esc(w))
			}
			i = j
		default:
			b.WriteString(esc(string(c)))
			i++
		}
	}
	return b.String()
}

func isWord(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
