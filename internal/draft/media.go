package draft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/validate"
)

// need is one picture the storyboard asks for.
type need struct {
	Key   string   `json:"key"`
	Show  string   `json:"show"`
	How   string   `json:"how"` // photo | cutout | logo | footage | meme | sticker | moving | stock | page | record
	Query string   `json:"query"`
	Alts  []string `json:"alts,omitempty"`
	Else  *need    `json:"else,omitempty"`  // taken when nobody finds the first
	Words string   `json:"words,omitempty"` // where a meme has words of its own: top | bottom
	URL   string   `json:"url,omitempty"`
	Do    string   `json:"do,omitempty"`   // what happens on a page while it is filmed
	Film  bool     `json:"film,omitempty"` // an app or the screen: a clip, not a picture
	Path  string   `json:"path,omitempty"` // a file an AI with full access made or found
	Of    string   `json:"of,omitempty"`   // one of the person's own pictures, to be cut out

	found []candidate
	sheet string // the picture the AI judges
	at    float64
	pick  *candidate
	got   string // library id, before it is placed
	Asset string `json:"asset,omitempty"` // library id once fetched
	Lost  bool   `json:"lost,omitempty"`  // nobody could find it
	bare  bool   // a picture of the person without a background
	tried int
	waits int       // times a busy source was waited for
	until time.Time // look again then
	shut  []string  // sources that could not be asked, and why
}

// unasked notes a source that is missing or busy, for telling the person.
func (n *need) unasked(err error) {
	var key *assets.NoKey
	var busy *assets.Busy
	why := ""
	switch {
	case errors.As(err, &key):
		why = strings.ToUpper(key.Name[:1]) + key.Name[1:] + " is not connected yet (add it in Preferences)"
	case errors.As(err, &busy):
		why = busy.Host + " wants us to wait until " + busy.Until.Format("15:04")
	default:
		return
	}
	if !slices.Contains(n.shut, why) {
		n.shut = append(n.shut, why)
	}
}

// Why says which sources could not be asked for a picture nobody found.
func (n *need) Why() string { return strings.Join(n.shut, "; ") }

type candidate struct {
	title string
	file  string
	res   assets.Result
	video string // page of an online video
}

// gif reports whether the picture moves and comes from Giphy.
func (n *need) gif() bool { return n.How == "meme" || n.How == "sticker" || n.How == "moving" }

// clear reports whether it comes without a background.
func (n *need) clear() bool {
	return n.bare || n.How == "cutout" || n.How == "sticker" || n.How == "moving"
}

// tries are the search words, best first.
func (n *need) tries() []string {
	out := []string{}
	for _, q := range append([]string{n.Query}, n.Alts...) {
		if q = strings.TrimSpace(q); q != "" {
			out = append(out, q)
		}
	}
	return out
}

// each runs fn for every item, at most limit at a time.
func each[T any](items []T, limit int, fn func(T)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, limit)
	for _, it := range items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			fn(it)
		}()
	}
	wg.Wait()
}

// batchSize is how many pictures are found, judged and placed together. Small,
// so the video fills in while it is made and little is lost when it stops.
const batchSize = 6

func (d *job) batch(ctx context.Context, needs []*need) {
	for range 9 { // the first search words, the alternatives, another picture, and waiting for a busy source
		var open, waiting []*need
		var until time.Time
		for _, n := range needs {
			switch {
			case n.Asset != "" || n.Lost:
			case time.Now().Before(n.until):
				waiting = append(waiting, n)
				if n.until.After(until) {
					until = n.until
				}
			default:
				open = append(open, n)
			}
		}
		if len(open) == 0 && len(waiting) > 0 {
			if d.single {
				d.step("The picture sites are busy. Trying again in %d seconds", int(time.Until(until).Seconds())+1)
			}
			select {
			case <-time.After(time.Until(until)):
			case <-ctx.Done():
			}
			open = waiting
		}
		if len(open) == 0 || ctx.Err() != nil {
			return
		}
		d.attempt(ctx, open)
	}
}

// attempt looks for each picture once. Nobody waits for another batch.
func (d *job) attempt(ctx context.Context, needs []*need) {
	each(needs, 3, func(n *need) { n.got = ""; d.search(ctx, n) })
	var judge, fetch []*need
	for _, n := range needs {
		if len(n.found) > 0 && n.got == "" {
			judge = append(judge, n)
		}
	}
	judged := d.judge(ctx, judge)
	if judged != nil {
		d.logf("%v", judged)
	}
	for _, n := range judge {
		if judged != nil && n.pick == nil {
			n.tried-- // nobody looked at these: same words again next round
		} else if n.pick != nil {
			fetch = append(fetch, n)
		}
	}
	each(fetch, 2, func(n *need) { d.fetch(ctx, n) })
	if ctx.Err() != nil {
		return
	}
	d.placing.Lock()
	defer d.placing.Unlock()
	for _, n := range needs {
		n.Asset = n.got
		if n.Asset == "" && n.tried >= max(1, len(n.tries())) {
			if !d.instead(n) {
				n.Lost = true
			}
		}
	}
	have, all := d.count()
	d.placing.Unlock() // step counts them too
	d.step("Found %d of %d photos, GIFs and clips", have, all)
	d.placing.Lock()
	if len(d.board.Beats) > 0 {
		d.assemble()
		if err := d.save(); err != nil {
			d.logf("save: %v", err)
		}
	}
}

// instead goes on with the other picture the storyboard named, so that nobody
// has to be asked again. The program changes the shot to suit in assemble.
func (d *job) instead(n *need) bool {
	e := n.Else
	n.Else = nil
	if e == nil || strings.TrimSpace(e.Query) == "" || d.o.OwnOnly || !slices.Contains([]string{"photo", "cutout", "meme", "sticker", "moving", "stock", "footage"}, e.How) {
		return false
	}
	d.logf("%s: %q was not found, looking for %q instead", n.Key, n.Show, e.Show)
	n.Show, n.How, n.Query, n.Alts = e.Show, e.How, e.Query, e.Alts
	n.Words, n.URL, n.Do = "", "", ""
	n.tried, n.waits, n.until = 0, 0, time.Time{}
	return true
}

// collect finds, judges and fetches every open need. Pictures nobody could
// find are marked lost, so the storyboard can be changed.
func (d *job) collect(ctx context.Context) error {
	{
		var open []*need
		for _, n := range d.needs {
			if n.Asset == "" && !n.Lost && d.wanted(n) {
				open = append(open, n)
			}
		}
		if len(open) == 0 || ctx.Err() != nil {
			return ctx.Err()
		}
		if !online() && slices.ContainsFunc(open, func(n *need) bool { return n.Of == "" }) {
			if d.single {
				return errors.New("there is no internet connection, so no new pictures can be found")
			}
			return errors.New("the internet connection is gone, so no pictures can be found. Everything so far is saved: carry on later with `mascut create --resume " + d.top().o.Dir + "`")
		}
		if off := notConnected(); len(off) > 0 && !d.toldKeys && !d.o.OwnOnly {
			d.toldKeys = true
			d.step("Not connected: %s. Their pictures are left out. Free keys go into Preferences", strings.Join(off, " and "))
		}
		d.step("Looking for %d pictures and clips", len(open))
		var batches [][]*need
		for len(open) > 0 {
			k := min(batchSize, len(open))
			batches, open = append(batches, open[:k]), open[k:]
		}
		each(batches, 4, func(b []*need) { d.batch(ctx, b) })
	}
	for _, n := range d.needs {
		n.Lost = n.Lost || n.Asset == ""
	}
	return ctx.Err()
}

// count says how many of the pictures the storyboard uses have been found.
func (d *job) count() (have, all int) {
	for _, n := range d.needs {
		if n.How == own || !d.wanted(n) {
			continue
		}
		all++
		if n.Asset != "" {
			have++
		}
	}
	return have, all
}

// wanted reports whether the storyboard still uses a picture.
func (d *job) wanted(n *need) bool {
	if d.single {
		return true
	}
	data, _ := json.Marshal(d.board.Beats)
	// An AI often leaves out the @, so the field decides, not the mark.
	used := regexp.MustCompile(`"(asset|vs|bg|avatar)":"@?` + regexp.QuoteMeta(n.Key) + `"`)
	if used.Match(data) || n.How == "logo" {
		return true
	}
	for _, nm := range d.board.Names {
		if strings.TrimPrefix(nm.Media, "@") == n.Key {
			return true
		}
	}
	return false
}

var badKey = regexp.MustCompile(`[^a-z0-9-]+`)

func (d *job) id(n *need) string {
	return d.lib.MakeID(d.slug + "-" + badKey.ReplaceAllString(strings.ToLower(n.Key), "-"))
}

// sources are the providers and kinds to try for a picture, best first. Never
// "web": pictures of unknown owners are only ever picked by a person.
func sources(how string) [][2]string {
	switch how {
	case "sticker":
		return [][2]string{{"giphy", "sticker"}}
	case "meme", "moving":
		return [][2]string{{"giphy", "gif"}}
	case "stock":
		return [][2]string{{"unsplash", "image"}, {"openverse", "image"}}
	}
	return [][2]string{{"wikipedia", "image"}, {"wikimedia", "image"}, {"openverse", "image"}, {"unsplash", "image"}}
}

func (d *job) search(ctx context.Context, n *need) {
	n.found, n.pick = nil, nil
	if n.Of != "" {
		n.tried = 9 // there is only this one
		if err := d.cutMine(ctx, n); err != nil {
			d.logf("%s: %v", n.Key, err)
		}
		return
	}
	q := ""
	if t := n.tries(); n.tried < len(t) {
		q = t[n.tried]
	}
	n.tried++
	var soon time.Time // when a source that was busy can be asked again
	fail := func(err error) {
		if busy := (*assets.Busy)(nil); errors.As(err, &busy) && time.Until(busy.Until) < 90*time.Second && (soon.IsZero() || busy.Until.Before(soon)) {
			soon = busy.Until
		}
		if err != nil {
			d.logf("%s (%s %q): %v", n.Key, n.How, q, err)
			n.unasked(err)
		}
	}
	defer func() {
		// Nothing was found only because someone was busy, and there are no
		// other words and no other picture to go on with: once more later.
		last := n.tried >= max(1, len(n.tries())) && n.Else == nil
		if last && len(n.found) == 0 && n.got == "" && !soon.IsZero() && n.waits < 1 {
			n.waits++
			n.tried--
			n.until = soon.Add(time.Second)
		}
	}()
	switch n.How {
	case "logo":
		e, err := d.lib.Logo(q, assets.AddOptions{ID: d.id(n)})
		if err == nil {
			n.got = e.ID
		}
		fail(err)
		return
	case "page":
		for _, s := range d.sources {
			if s.URL == n.URL && s.Asset != "" { // opened before, headline and all
				n.got = s.Asset
				return
			}
		}
		if d.pages != nil {
			d.pages.Lock()
			defer d.pages.Unlock()
		}
		var e assets.Entry
		a, err := d.lib.Article(ctx, n.URL, d.spec.Width, d.spec.Height, assets.AddOptions{ID: d.id(n)})
		if err == nil {
			ok := false
			if e, ok = d.lib.Get(a.Shot); !ok { // no headline to aim at: the top of the page
				e, err = d.lib.Shot(n.URL, "", assets.AddOptions{ID: d.id(n)})
			}
		}
		if err != nil {
			fail(err)
			n.tried = len(n.tries()) + 1 // the page will not load a second time either
			return
		}
		n.found = []candidate{{title: e.Title, file: d.lib.Path(e), res: assets.Result{Provider: "page", ID: e.ID}}}
	case "record":
		if err := d.film(ctx, n); err != nil {
			fail(err)
			n.tried = len(n.tries()) + 1
		}
		return
	case "footage":
		d.footage(ctx, n, q, fail)
		return
	default:
		for _, f := range sources(n.How) {
			p, err := assets.ProviderByName(f[0])
			if err != nil {
				fail(err)
				continue
			}
			rs, err := p.Search(q, f[1], 8)
			fail(err)
			var got []*candidate
			for _, r := range rs {
				if len(n.found)+len(got) < 6 && n.gif() == (r.Kind == "video" || r.Kind == "gif") {
					file := filepath.Join(d.work, fmt.Sprintf("%s-%d-%s-%d%s", n.Key, n.tried, f[0], len(got), r.Ext()))
					got = append(got, &candidate{title: r.Title, file: file, res: r})
				}
			}
			each(got, 3, func(c *candidate) {
				err := ctx.Err()
				if err == nil {
					err = c.res.Download(c.file)
				}
				if err != nil {
					fail(err)
					c.file = ""
				}
			})
			for _, c := range got {
				if c.file != "" {
					n.found = append(n.found, *c)
				}
			}
			if len(n.found) >= 3 {
				break
			}
		}
	}
	if len(n.found) > 0 {
		n.sheet = filepath.Join(d.work, n.Key+".png")
		var files []string
		for _, c := range n.found {
			files = append(files, c.file)
		}
		if err := Tile(files, n.sheet); err != nil {
			fail(err)
			n.found = nil
		}
	}
}

// footage looks for free video first (Wikimedia Commons), then on YouTube.
func (d *job) footage(ctx context.Context, n *need, q string, fail func(error)) {
	n.sheet = filepath.Join(d.work, n.Key+".png")
	if p, err := assets.ProviderByName("wikimedia"); err == nil {
		rs, err := p.Search(q, "video", 6)
		fail(err)
		for _, r := range rs {
			if r.Kind != "video" || r.Size > 30<<20 || ctx.Err() != nil {
				continue
			}
			if _, used := d.videos.LoadOrStore(r.PageURL, true); used {
				continue
			}
			file := filepath.Join(d.work, fmt.Sprintf("%s-%d%s", n.Key, n.tried, r.Ext()))
			err := r.Download(file)
			if err == nil {
				err = assets.FrameSheet(file, n.sheet)
			}
			if err != nil {
				fail(err)
				continue
			}
			n.found = []candidate{{title: r.Title, file: file, res: r}}
			return
		}
	}
	if d.noYouTube.Load() {
		return
	}
	vs, err := assets.SearchVideos(ctx, q, 8)
	fail(err)
	for _, v := range vs {
		if v.Duration < 8 || v.Duration > 900 || strings.Contains(strings.ToLower(v.Uploader), "fireship") || d.noYouTube.Load() {
			continue
		}
		if _, used := d.videos.LoadOrStore(v.URL, true); used {
			continue
		}
		if _, err := assets.ClipSheet(v.URL, n.sheet, 2, 0, 0); err != nil {
			fail(err)
			// One video may be refused on its own. Three in a row mean that
			// YouTube refuses us: do not keep asking.
			if strings.Contains(err.Error(), "403") && d.refusals.Add(1) >= 3 {
				d.noYouTube.Store(true)
				return
			}
			continue
		}
		d.refusals.Store(0)
		n.found = []candidate{{title: v.Title, video: v.URL}}
		return
	}
}

func (d *job) judge(ctx context.Context, needs []*need) error {
	if len(needs) == 0 {
		return nil
	}
	var groups [][]*need
	for len(needs) > 0 {
		n := min(8, len(needs))
		groups = append(groups, needs[:n])
		needs = needs[n:]
	}
	var mu sync.Mutex
	var firstErr error
	sees := agent.Sees(d.o.Engine, agent.Fast)
	each(groups, 3, func(g []*need) {
		var images []string
		prompt := judgePrompt(g)
		if !sees {
			prompt = titlesPrompt(g)
		}
		for _, n := range g {
			if !sees {
				break
			}
			jpg := strings.TrimSuffix(n.sheet, ".png") + ".jpg"
			if err := run.FFmpeg("-i", n.sheet, "-vf", "scale='min(1500,iw)':-2", "-q:v", "4", jpg); err == nil {
				images = append(images, jpg)
			}
		}
		var answer string
		var err error
		for range 2 { // a request can hang, for example after the computer slept
			var limited context.Context
			var stop context.CancelFunc
			limited, stop = context.WithTimeout(ctx, 100*time.Second)
			answer, err = agent.Ask(limited, agent.Request{Engine: d.o.Engine, Prompt: prompt, Images: images, Effort: "low", Tier: agent.Fast}, nil)
			stop()
			if err == nil || ctx.Err() != nil {
				break
			}
		}
		var r struct {
			Picks map[string]struct {
				Pick  string  `json:"pick"`
				At    float64 `json:"at"`
				Why   string  `json:"why"`
				Words string  `json:"words"`
			} `json:"picks"`
		}
		if err == nil {
			err = agent.Read(answer, &r)
		}
		if err != nil {
			mu.Lock()
			firstErr = fmt.Errorf("choosing pictures: %w", err)
			mu.Unlock()
			return
		}
		for _, n := range g {
			p, ok := verdict(r.Picks, n.Key)
			if !ok {
				d.logf("%s: no verdict in the answer: %s", n.Key, answer)
				continue
			}
			d.logf("%s: picked %q at %.1f (%s)", n.Key, p.Pick, p.At, p.Why)
			if len(p.Pick) == 1 {
				if i := int(p.Pick[0]) - 'A'; i >= 0 && i < len(n.found) {
					n.pick, n.at, n.Words = &n.found[i], p.At, p.Words
				}
			}
		}
	})
	return firstErr
}

// verdict finds the answer for key. The AI often answers with the name of the
// picture file it saw; reading only the bare key once threw every find away.
func verdict[T any](picks map[string]T, key string) (T, bool) {
	for k, v := range picks {
		k = strings.TrimPrefix(strings.TrimSpace(k), "@")
		if strings.EqualFold(strings.TrimSuffix(k, filepath.Ext(k)), key) || strings.EqualFold(k, key) {
			return v, true
		}
	}
	var none T
	return none, false
}

// clipLen is how much of an online video is kept: enough for any shot.
const clipLen = 4.6

// movingLen is the same for a GIF whose background is removed; it loops.
const movingLen = 2.4

func (d *job) fetch(ctx context.Context, n *need) {
	c := n.pick
	n.pick = nil
	fail := func(err error) { d.logf("%s: %v", n.Key, err) }
	id := d.id(n)
	switch {
	case c.video != "":
		e, err := d.lib.Clip(c.video, assets.ClipOptions{At: n.at, Dur: clipLen, AddOptions: assets.AddOptions{ID: id}})
		if err != nil {
			fail(err)
			return
		}
		n.got = e.ID
	case c.res.Provider == "page":
		n.got = c.res.ID
	default:
		r := c.res
		if p, err := assets.ProviderByName(r.Provider); err == nil {
			if full, err := p.Get(r.ID); err == nil { // also tells Unsplash it is used
				r = full
			}
		}
		photo := id
		if n.How == "cutout" || n.How == "moving" {
			photo = d.lib.MakeID(id + "-photo")
		}
		o := assets.AddOptions{ID: photo}
		if n.How == "footage" {
			o.Trim = []float64{n.at, n.at + clipLen}
		}
		if n.How == "moving" { // removing a background takes 0.4 s a frame
			o.Trim = []float64{0, firstCut(c.file, movingLen)}
		}
		e, err := d.lib.AddResult(r, o)
		if err != nil {
			fail(err)
			return
		}
		if n.How == "cutout" || n.How == "moving" {
			d.cut.Lock() // the AI model uses every core on its own
			defer d.cut.Unlock()
			if ctx.Err() != nil {
				return
			}
			if d.noCut.Load() { // all the others would wait as long
				fail(errors.New("removing backgrounds takes too long here"))
				return
			}
			first := ""
			if !assets.QuickCut() {
				first = ". The first time takes a few minutes"
			}
			d.step("Removing the background of a picture%s", first)
			if e, err = d.lib.Cutout(e.ID, assets.AddOptions{ID: id}); err != nil {
				fail(err)
				if errors.Is(err, proc.ErrSlow) {
					d.noCut.Store(true)
					d.step("Removing backgrounds takes too long here, so the video goes on without it")
				}
				return
			}
		}
		n.got = e.ID
	}
}

// notConnected names the picture sources that still need a key.
func notConnected() (names []string) {
	for _, name := range []string{"giphy", "unsplash"} {
		if _, err := assets.ProviderByName(name); err != nil {
			names = append(names, strings.ToUpper(name[:1])+name[1:])
		}
	}
	return names
}

const wantsGIFs = "moving memes or GIF stickers"

// unconnected tells the AI what it cannot have. Without it, two of three
// pictures of a storyboard were GIFs that nobody could fetch.
func unconnected() string {
	off, out := notConnected(), ""
	if slices.Contains(off, "Giphy") {
		out += "\n- Giphy is not connected on this computer, so there are no GIFs. Never use \"meme\", \"sticker\" or \"moving\", also not as \"else\". This goes before every rule about GIFs, memes and stickers above: use footage, photos, cutouts, drawn arrows and pointers, and text stickers instead."
	}
	if slices.Contains(off, "Unsplash") {
		out += "\n- Unsplash is not connected, so prefer \"photo\" with a literal name to \"stock\"."
	}
	return out
}

// possible leaves out what cannot be fixed without a source.
func possible(is []validate.Issue) []validate.Issue {
	if !slices.Contains(notConnected(), "Giphy") {
		return is
	}
	return slices.DeleteFunc(is, func(i validate.Issue) bool { return strings.Contains(i.Msg, wantsGIFs) })
}

// recut mends a draft made before cutouts were checked: a picture that was
// wiped away is cut out again, or looked for again.
func (d *job) recut() {
	for _, n := range d.needs {
		if n.Asset == "" || n.How != "cutout" && n.How != "moving" {
			continue
		}
		e, ok := d.lib.Get(n.Asset)
		if ok && assets.CleanCut(d.lib.Path(e)) == nil {
			continue
		}
		again, err := d.lib.Cutout(n.Asset+"-photo", assets.AddOptions{ID: d.lib.MakeID(n.Asset)})
		if err != nil {
			d.logf("%s: %v", n.Key, err)
			n.Asset = ""
			continue
		}
		n.Asset = again.ID
		d.logf("%s: cut out again", n.Key)
	}
}

// inventory tells the AI what it can use.
func (d *job) inventory() string {
	var b strings.Builder
	for _, n := range d.needs {
		if n.How == own {
			continue // listed on their own
		}
		state := n.How
		if n.Lost {
			state = "NOT FOUND, do not use"
		}
		fmt.Fprintf(&b, "@%s (%s): %s\n", n.Key, state, n.Show)
	}
	b.WriteString(d.mineText())
	if d.noYouTube.Load() {
		b.WriteString("Online video could not be downloaded today. Ask for footage only where a free video on Wikimedia Commons is likely (government, space, factories, history). Otherwise use photos, cutouts and memes.\n")
	}
	return b.String()
}

func (d *job) logf(f string, a ...any) {
	d.logMu.Lock()
	defer d.logMu.Unlock()
	if d.log == nil {
		name := "draft.log"
		if d.single {
			name = "find.log"
		}
		how := os.O_TRUNC
		if d.o.Resume { // what happened before the stop is worth reading
			how = os.O_APPEND
		}
		d.log, _ = os.OpenFile(d.pr.Path(".mascut", name), os.O_CREATE|os.O_WRONLY|how, 0o644)
	}
	fmt.Fprintf(d.log, time.Now().Format("15:04:05 ")+f+"\n", a...)
}
