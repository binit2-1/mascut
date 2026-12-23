// Package align matches the script (what the narrator meant to say) to the
// transcript (what Whisper heard, with timings). The result is the script's
// own words with Whisper's timings, so captions are spelled correctly even when
// recognition is wrong ("borrow" heard as "moral").
package align

import (
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// Words aligns script tokens to recognised words with an edit-distance
// alignment (match, substitute, insert, delete). Script words with no partner
// get timings interpolated from their neighbours.
func Words(script string, heard []transcript.Word) []transcript.Word {
	tokens := strings.Fields(script)
	if len(tokens) == 0 || len(heard) == 0 {
		return nil
	}
	match := Match(script, heard)
	out := make([]transcript.Word, len(tokens))
	for i, t := range tokens {
		out[i].Text = t
		if match[i] >= 0 {
			out[i].Start, out[i].End = heard[match[i]].Start, heard[match[i]].End
		} else {
			out[i].Start, out[i].End = -1, -1
		}
	}
	interpolate(out, heard[len(heard)-1].End)
	return out
}

// Match says which heard word stands for each word of the script; -1 for a
// word that was not heard.
func Match(script string, heard []transcript.Word) []int {
	tokens := strings.Fields(script)
	n, m := len(tokens), len(heard)
	a := make([]string, n)
	for i, t := range tokens {
		a[i] = transcript.Norm(t)
	}
	b := make([]string, m)
	for j, w := range heard {
		b[j] = transcript.Norm(w.Text)
	}

	// cost[i][j] = cost of aligning a[:i] with b[:j]
	cost := make([][]int, n+1)
	for i := range cost {
		cost[i] = make([]int, m+1)
		cost[i][0] = 2 * i
	}
	for j := 0; j <= m; j++ {
		cost[0][j] = 2 * j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			sub := swap(a[i-1], b[j-1])
			cost[i][j] = min(cost[i-1][j-1]+sub, cost[i-1][j]+2, cost[i][j-1]+2)
		}
	}

	// Walk back to find which heard word each script token maps to.
	match := make([]int, n)
	for i := range match {
		match[i] = -1
	}
	i, j := n, m
	for i > 0 && j > 0 {
		sub := swap(a[i-1], b[j-1])
		switch {
		case cost[i][j] == cost[i-1][j-1]+sub:
			match[i-1] = j - 1
			i, j = i-1, j-1
		case cost[i][j] == cost[i-1][j]+2:
			i-- // script word not heard
		default:
			j-- // extra heard word
		}
	}

	return match
}

// swap is the cost of hearing b where a was written: a word that is nearly
// the same fits better than any other. Leaving a word out costs 2.
func swap(a, b string) int {
	switch {
	case a == b:
		return 0
	case Differ(a, b) < 0.5:
		return 1
	}
	return 2
}

// Differ is the share of letters that are different, from 0 to 1.
func Differ(a, b string) float64 {
	x, y := []rune(a), []rune(b)
	if len(x) == 0 || len(y) == 0 {
		return 1
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := range x {
		diag := row[0]
		row[0] = i + 1
		for j := range y {
			cost := 1
			if x[i] == y[j] {
				cost = 0
			}
			diag, row[j+1] = row[j+1], min(row[j+1]+1, row[j]+1, diag+cost)
		}
	}
	return float64(row[len(y)]) / float64(max(len(x), len(y)))
}

// interpolate fills words with Start < 0 by splitting the gap between the
// nearest timed neighbours evenly.
func interpolate(ws []transcript.Word, total float64) {
	for i := 0; i < len(ws); {
		if ws[i].Start >= 0 {
			i++
			continue
		}
		k := i
		for k < len(ws) && ws[k].Start < 0 {
			k++
		}
		from := 0.0
		if i > 0 {
			from = ws[i-1].End
		}
		to := total
		if k < len(ws) {
			to = ws[k].Start
		}
		step := (to - from) / float64(k-i)
		for x := i; x < k; x++ {
			ws[x].Start = from + step*float64(x-i)
			ws[x].End = ws[x].Start + step
		}
		i = k
	}
}

// Beats sets each beat's Start/End from the aligned words. Beat i spans from
// its first word to the start of beat i+1, so there are no gaps; the last beat
// ends tail seconds after its last word. Locked beats (hand-timed in the
// editor) keep their times, and their neighbours stop at their edges.
func Beats(p *plan.Plan, words []transcript.Word, tail float64) {
	type span struct{ s, e float64 }
	locked := map[int]span{}
	for i, b := range p.Beats {
		if b.Locked {
			locked[i] = span{b.Start, b.End}
		}
	}
	defer func() {
		for i, sp := range locked {
			p.Beats[i].Start, p.Beats[i].End = sp.s, sp.e
			if i > 0 && !p.Beats[i-1].Locked {
				p.Beats[i-1].End = sp.s
			}
			if i+1 < len(p.Beats) && !p.Beats[i+1].Locked {
				p.Beats[i+1].Start = sp.e
			}
		}
	}()
	k := 0
	for i := range p.Beats {
		n := len(strings.Fields(p.Beats[i].Text))
		if k >= len(words) {
			break
		}
		p.Beats[i].Start = round(words[k].Start)
		k += n
		if k > len(words) {
			k = len(words)
		}
		p.Beats[i].End = round(words[k-1].End)
	}
	if len(p.Beats) > 0 {
		p.Beats[0].Start = 0
	}
	for i := 0; i+1 < len(p.Beats); i++ {
		p.Beats[i].End = p.Beats[i+1].Start
	}
	if len(p.Beats) > 0 {
		last := &p.Beats[len(p.Beats)-1]
		last.End = round(last.End + tail)
	}
}

// ScriptOf joins beat texts into the full narration script.
func ScriptOf(p *plan.Plan) string {
	var parts []string
	for _, b := range p.Beats {
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, " ")
}

func round(f float64) float64 { return float64(int(f*1000+0.5)) / 1000 }
