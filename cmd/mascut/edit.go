package main

// Timeline tools for coding agents (and people at a terminal). They make the
// same edits as the editor's timeline and inspector, through the same code:
// each command is one change, checked before it is saved, kept in history
// (mascut edit undo), and shown live in an open editor.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
)

func init() {
	register("timeline", "[dir] [--json] [--at T]  list beats, shots, overlays and sounds with their refs and times", cmdTimeline)
	register("edit", "<move|trim|split|delete|insert|set|edge|batch|undo> ... [--dir D]  change the timeline (see `mascut edit -h`)", cmdEdit)
	register("frame", "[dir] --at 1.5[,3,7.2] [-o out.png]  render frames of the current plan to look at (several → one contact sheet)", cmdFrame)
}

const editHelp = `usage: mascut edit <op> ... [--dir D]

Refs name a beat (b03) or an item in it: b03:shot:1, b03:overlay:0.
Get them from ` + "`mascut timeline`" + `. Times are seconds from the start of the video.

  move   <ref> --to T                 move an item so it starts at T
  trim   <ref> [--start T] [--end T]  change where an item starts or ends
  split  --at T                       cut the shot under T in two
  delete <ref> [ref ...]              remove items (a beat's only shot stays)
  insert shot|overlay|sound --at T [--end T] key=value ...
                                      add an item, e.g.
                                      insert overlay --at 3.2 type=sticker text="one owner" style=red
                                      insert shot --at 5 --end 6.4 type=image asset=ferris
                                      insert sound --word "panic" asset=sfx:buzzer gain=0.3
                                      insert sound --at 12 hush=1.5    (only a pause in the music)
  set    <ref> key=value ...          change fields; values are JSON when they parse
                                      (y=20, highlight=[2,3], muted=false), text otherwise;
                                      key=null removes the field
  edge   <beat> --at T                move the start of a beat (and the end of the one before)
  batch  [file.json | -]              a JSON array of edits applied as one change
                                      ({"op":"set","ref":{"beat":"b02","kind":"overlay","index":0},"field":"y","value":20})
  mark   --at T ["note"]               pin a note to a time (the human reads markers on the timeline)
  unmark <n>                          remove marker n (from ` + "`mascut timeline`" + `)
  undo                                bring back plan.json from before the last change
`

func cmdEdit(args []string) error {
	fs := flags("edit")
	fs.Usage = func() { fmt.Fprint(fs.Output(), editHelp) }
	dir := fs.String("dir", ".", "project folder")
	to := fs.Float64("to", -1, "new start (move)")
	at := fs.Float64("at", -1, "time in seconds")
	start := fs.Float64("start", -1, "new start (trim)")
	end := fs.Float64("end", -1, "new end (trim, insert)")
	word := fs.String("word", "", "insert sound: right after these spoken words")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		fs.Usage()
		return errors.New("need an operation")
	}
	op, rest := pos[0], pos[1:]
	pr, err := project.Open(*dir)
	if err != nil {
		return err
	}
	if op == "undo" {
		if err := pipeline.Undo(pr); err != nil {
			return err
		}
		fmt.Println("restored plan.json from before the last change")
		return nil
	}
	pl, err := pr.Plan()
	if err != nil {
		return err
	}
	need := func(v float64, name string) (float64, error) {
		if v < 0 {
			return 0, fmt.Errorf("%s needs --%s <seconds>", op, name)
		}
		return v, nil
	}
	ref := func() (plan.Ref, error) {
		if len(rest) == 0 {
			return plan.Ref{}, fmt.Errorf("%s needs a ref (see `mascut timeline`)", op)
		}
		return plan.ParseRef(rest[0])
	}

	var edits []plan.Edit
	switch op {
	case "move":
		r, err := ref()
		if err != nil {
			return err
		}
		t, err := need(*to, "to")
		if err != nil {
			return err
		}
		edits = append(edits, plan.Edit{Op: "move", Ref: r, Start: t})
	case "trim":
		r, err := ref()
		if err != nil {
			return err
		}
		it, ok := findItem(pl, r)
		if !ok {
			return fmt.Errorf("no item %s", r)
		}
		s, e := it.Start, it.End
		if *start >= 0 {
			s = *start
		}
		if *end >= 0 {
			e = *end
		}
		if *start < 0 && *end < 0 {
			return errors.New("trim needs --start and/or --end")
		}
		edits = append(edits, plan.Edit{Op: "trim", Ref: r, Start: s, End: e})
	case "split":
		t, err := need(*at, "at")
		if err != nil {
			return err
		}
		edits = append(edits, plan.Edit{Op: "split", T: t})
	case "delete":
		if len(rest) == 0 {
			return errors.New("delete needs at least one ref")
		}
		var refs []plan.Ref
		for _, s := range rest {
			r, err := plan.ParseRef(s)
			if err != nil {
				return err
			}
			refs = append(refs, r)
		}
		// Later indices first, so earlier deletes do not shift them.
		sort.SliceStable(refs, func(i, j int) bool { return refs[i].Index > refs[j].Index })
		for _, r := range refs {
			edits = append(edits, plan.Edit{Op: "delete", Ref: r})
		}
	case "insert":
		if len(rest) == 0 {
			return errors.New("insert needs shot, overlay or sound")
		}
		t := *at
		if rest[0] != "sound" || *word == "" {
			if t, err = need(*at, "at"); err != nil {
				return err
			}
		}
		obj, err := keyValues(rest[1:])
		if err != nil {
			return err
		}
		e := plan.Edit{Op: "insert", Start: max(t, 0), End: max(*end, 0), Word: *word}
		raw, _ := json.Marshal(obj)
		switch rest[0] {
		case "shot":
			e.Visual = &plan.Visual{}
			err = strictJSON(raw, e.Visual)
		case "overlay":
			e.Overlay = &plan.Overlay{}
			err = strictJSON(raw, e.Overlay)
		case "sound":
			e.Sound = &plan.Sound{}
			err = strictJSON(raw, e.Sound)
		default:
			return errors.New("insert needs shot, overlay or sound")
		}
		if err != nil {
			return fmt.Errorf("insert %s: %w", rest[0], err)
		}
		edits = append(edits, e)
	case "set":
		r, err := ref()
		if err != nil {
			return err
		}
		obj, err := keyValues(rest[1:])
		if err != nil {
			return err
		}
		if len(obj) == 0 {
			return errors.New("set needs key=value pairs")
		}
		raw, _ := json.Marshal(obj)
		edits = append(edits, plan.Edit{Op: "set", Ref: r, Value: raw})
	case "edge":
		if len(rest) == 0 {
			return errors.New("edge needs a beat id")
		}
		t, err := need(*at, "at")
		if err != nil {
			return err
		}
		edits = append(edits, plan.Edit{Op: "edge", Ref: plan.Ref{Beat: rest[0], Kind: "beat"}, Start: t})
	case "mark":
		t, err := need(*at, "at")
		if err != nil {
			return err
		}
		e := plan.Edit{Op: "mark", T: t}
		if len(rest) > 0 {
			e.Value, _ = json.Marshal(strings.Join(rest, " "))
		}
		edits = append(edits, e)
	case "unmark":
		if len(rest) == 0 {
			return errors.New("unmark needs a marker number")
		}
		n, err := strconv.Atoi(rest[0])
		if err != nil {
			return fmt.Errorf("marker number: %w", err)
		}
		edits = append(edits, plan.Edit{Op: "unmark", Ref: plan.Ref{Kind: "marker", Index: n}})
	case "batch":
		var r io.Reader = os.Stdin
		if len(rest) > 0 && rest[0] != "-" {
			f, err := os.Open(rest[0])
			if err != nil {
				return err
			}
			defer f.Close()
			r = f
		}
		d := json.NewDecoder(r)
		d.DisallowUnknownFields()
		if err := d.Decode(&edits); err != nil {
			return fmt.Errorf("batch: %w", err)
		}
		if len(edits) == 0 {
			return errors.New("batch: no edits")
		}
	default:
		fs.Usage()
		return fmt.Errorf("unknown operation %q", op)
	}

	refs, pl, err := pipeline.Edit(pr, edits)
	if err != nil {
		return err
	}
	touched := map[string]bool{}
	printed := false
	for _, r := range refs {
		printed = printed || r.Kind == "marker" || r.Beat != ""
		if r.Kind == "marker" {
			fmt.Println("ok marker", r.Index)
		} else if r.Beat != "" {
			fmt.Println("ok", r)
			touched[r.Beat] = true
		}
	}
	if !printed {
		fmt.Println("ok")
	}
	issues := append(validate.Check(pl, validate.Defaults()), pipeline.SoundIssues(pr, pl)...)
	others := 0
	for _, i := range issues {
		if touched[i.Beat] || i.Beat == "" || i.Level == validate.Error {
			fmt.Println(" ", i)
		} else {
			others++
		}
	}
	if others > 0 {
		fmt.Printf("  (%d other warnings: `mascut plan validate`)\n", others)
	}
	return nil
}

func findItem(pl *plan.Plan, r plan.Ref) (plan.Item, bool) {
	for _, it := range pl.Items() {
		if it.Ref == r.String() {
			return it, true
		}
	}
	return plan.Item{}, false
}

// keyValues reads key=value arguments; values that parse as JSON keep their
// type, anything else is a string.
func keyValues(args []string) (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for _, a := range args {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("%q: write key=value", a)
		}
		if json.Valid([]byte(v)) && v != "" {
			out[k] = json.RawMessage(v)
		} else {
			raw, _ := json.Marshal(v)
			out[k] = raw
		}
	}
	return out, nil
}

func strictJSON(raw []byte, v any) error {
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func cmdTimeline(args []string) error {
	fs := flags("timeline")
	asJSON := fs.Bool("json", false, "machine-readable output")
	at := fs.Float64("at", -1, "only what is on screen at this time")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	_, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	items := pl.Items()
	if *at >= 0 {
		var keep []plan.Item
		for _, it := range items {
			if *at >= it.Start && (*at < it.End) {
				keep = append(keep, it)
			}
		}
		items = keep
	}
	type beat struct {
		ID     string  `json:"id"`
		Start  float64 `json:"start"`
		End    float64 `json:"end"`
		Text   string  `json:"text"`
		Locked bool    `json:"locked,omitempty"`
	}
	var beats []beat
	for _, b := range pl.Beats {
		if *at >= 0 && (*at < b.Start || *at >= b.End) {
			continue
		}
		beats = append(beats, beat{b.ID, b.Start, b.End, b.Text, b.Locked})
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"title": pl.Title, "format": pl.Format, "duration": pl.Duration(), "beats": beats, "items": items,
			"markers": pl.Markers,
		})
	}
	fmt.Printf("%s  (%s, %.2fs)\n", pl.Title, pl.Format, pl.Duration())
	if len(pl.Markers) > 0 {
		fmt.Println("\nmarkers (notes from the human or an agent):")
		for i, m := range pl.Markers {
			fmt.Printf("  %d  %6.2f  %s\n", i, m.T, m.Note)
		}
	}
	for _, b := range beats {
		lock := ""
		if b.Locked {
			lock = "  [hand-timed]"
		}
		fmt.Printf("\n%s  %6.2f–%-6.2f  %q%s\n", b.ID, b.Start, b.End, b.Text, lock)
		for _, it := range items {
			if !strings.HasPrefix(it.Ref, b.ID+":") {
				continue
			}
			label := it.Label
			if len(label) > 48 {
				label = label[:47] + "…"
			}
			span := fmt.Sprintf("%6.2f–%-6.2f", it.Start, it.End)
			fmt.Printf("  %-16s %s %-8s %q\n", it.Ref, span, it.Type, label)
		}
	}
	return nil
}

func cmdFrame(args []string) error {
	fs := flags("frame")
	at := fs.String("at", "", "comma-separated times in seconds")
	every := fs.Float64("every", 0, "a frame every N seconds instead of --at")
	out := fs.String("o", "", "output PNG (default .mascut/frames/…)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	var ts []float64
	if *every > 0 {
		for t := *every / 2; t < pl.Duration() && len(ts) < 36; t += *every {
			ts = append(ts, t)
		}
	}
	for _, s := range strings.Split(*at, ",") {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		t, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return fmt.Errorf("--at %q: %w", s, err)
		}
		ts = append(ts, t)
	}
	if len(ts) == 0 {
		return errors.New("need --at 1.5[,3,…] or --every 2")
	}
	dir := pr.Path(".mascut", "frames")
	var files, labels []string
	for _, t := range ts {
		files = append(files, filepath.Join(dir, fmt.Sprintf("t%07.2f.png", t)))
		labels = append(labels, fmt.Sprintf("%.2fs", t))
	}
	ctx, stop := stoppable()
	defer stop()
	if err := pipeline.StillsContext(ctx, pr, pl, ts, files); err != nil {
		return err
	}
	if len(files) == 1 {
		if *out != "" {
			png, err := os.ReadFile(files[0]) // a rename fails between disks
			if err != nil {
				return err
			}
			if err := os.WriteFile(*out, png, 0o644); err != nil {
				return err
			}
			files[0] = *out
		}
		fmt.Println("wrote", files[0])
		return nil
	}
	if *out == "" {
		*out = filepath.Join(dir, "sheet.png")
	}
	cols := 3
	if len(files) > 9 {
		cols = 4
	}
	if err := pipeline.Sheet(files, labels, cols, *out); err != nil {
		return err
	}
	fmt.Println("wrote", *out)
	return nil
}
