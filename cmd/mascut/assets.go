package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/plan"
)

func init() {
	register("assets", "search|add|list|use|providers ...  local media library with provenance", cmdAssets)
}

const assetsHelp = `usage:
  mascut assets providers                         licensed sources and the env var each needs
  mascut assets search <provider> <query> [--kind image|video|gif|sticker] [-n 8]
  mascut assets add <provider:id> [--id name] [--trim 1.5-4] [--tag t]
  mascut assets add <url> [--id name] [--trim 1.5-4] [--own]
  mascut assets add <file> [--id name] [--own]                  (local file, e.g. a screen recording)
  mascut assets logo <name> [--id name]            brand logo (svgl, then Simple Icons)
  mascut assets clip <url|ytsearch:query> --at 12 --dur 3 [--id name]   footage via yt-dlp
  mascut assets clip <url|ytsearch:query> --sheet out.png              contact sheet to pick --at
  mascut assets shot <url> [--selector css] [--id name]                screenshot of a web page
  mascut assets meme <name or feeling> [--sheet out.png]               GIFs and transparent stickers on one sheet
  mascut assets cutout <asset-id> [--id name]      remove the background, also of moving clips (local AI model)
  mascut assets key <asset-id> [--color auto|green|blue|#hex] [--id name]   chroma key
  mascut assets list [query]
  mascut assets use <id> [dir]                     copy provenance into a project's plan.json
library: ` + "$MASCUT_LIBRARY or ~/.local/share/mascut/library"

func cmdAssets(args []string) error {
	if len(args) == 0 {
		fmt.Println(assetsHelp)
		return nil
	}
	sub, rest := args[0], args[1:]
	fs := flags("assets")
	kind := fs.String("kind", "", "image, video, gif or sticker (provider dependent)")
	n := fs.Int("n", 8, "number of search results")
	id := fs.String("id", "", "asset id to store under (default: from the title)")
	trim := fs.String("trim", "", "keep only this part of a video, e.g. 1.5-4")
	own := fs.Bool("own", false, "this is your own media (not third-party)")
	tag := fs.String("tag", "", "comma-separated search tags")
	at := fs.Float64("at", 0, "clip: start time in seconds")
	dur := fs.Float64("dur", 3, "clip: length in seconds")
	sheet := fs.String("sheet", "", "clip: write a contact sheet to this PNG instead of adding")
	selector := fs.String("selector", "", "shot: CSS selector of the element to keep")
	color := fs.String("color", "auto", "key: backdrop colour (auto, green, blue, #hex)")
	pos, err := parse(fs, rest)
	if err != nil {
		return err
	}
	lib, err := assets.Open(assets.DefaultDir())
	if err != nil {
		return err
	}
	switch sub {
	case "providers":
		for _, p := range assets.Providers {
			key := "no key needed"
			if p.EnvKey != "" {
				state := "not set"
				if os.Getenv(p.EnvKey) != "" {
					state = "set"
				}
				key = p.EnvKey + " (" + state + ")"
			}
			fmt.Printf("%-10s %-32s %s\n", p.Name, key, p.Terms)
		}
	case "search":
		if len(pos) < 2 {
			return errors.New("usage: mascut assets search <provider> <query>")
		}
		p, err := assets.ProviderByName(pos[0])
		if err != nil {
			return err
		}
		res, err := p.Search(strings.Join(pos[1:], " "), *kind, *n)
		if err != nil {
			return err
		}
		for _, r := range res {
			fmt.Printf("%s\n    %s | %s | by %s | %s\n", r.Ref(), r.Kind, truncate(r.Title, 60), r.Author, r.License)
		}
		if len(res) == 0 {
			fmt.Println("no results")
		} else {
			fmt.Println("\nadd one with: mascut assets add <ref> --id <short-name>")
		}
	case "add":
		if len(pos) != 1 {
			return errors.New("usage: mascut assets add <provider:id | url | file>")
		}
		o := assets.AddOptions{ID: *id, Own: *own}
		if *tag != "" {
			o.Tags = strings.Split(*tag, ",")
		}
		if *trim != "" {
			if o.Trim, err = parseTrim(*trim); err != nil {
				return err
			}
		}
		e, err := add(lib, pos[0], o)
		if err != nil {
			return err
		}
		fmt.Printf("added %q (%s, %s)\n  file:    %s\n  source:  %s\n  license: %s\n", e.ID, e.Kind, e.Source, lib.Path(e), e.SourceURL, e.License)
	case "meme":
		if len(pos) < 1 {
			return errors.New("usage: mascut assets meme <name of the meme or feeling> [--sheet choices.png]")
		}
		out := *sheet
		if out == "" {
			out = filepath.Join(os.TempDir(), "mascut-memes.png")
		}
		tmp, err := os.MkdirTemp("", "mascut-memes-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		rs, err := draft.FindMemes(strings.Join(pos, " "), tmp, out, min(*n, 6))
		if err != nil {
			return err
		}
		for i, r := range rs {
			what := "GIF"
			if r.Clear {
				what = "sticker, transparent"
			}
			fmt.Printf("%c  %-28s %-22s %s\n", 'A'+i, r.Ref(), what, truncate(r.Title, 60))
		}
		fmt.Printf("\nlook at %s, then: mascut assets add <ref> --id <short-name>\nremove a GIF's background with: mascut assets cutout <id>\n", out)
	case "logo", "clip", "shot", "cutout", "key":
		if len(pos) < 1 {
			return fmt.Errorf("usage: see `mascut assets`")
		}
		o := assets.AddOptions{ID: *id}
		if *tag != "" {
			o.Tags = strings.Split(*tag, ",")
		}
		var e assets.Entry
		switch sub {
		case "logo":
			e, err = lib.Logo(strings.Join(pos, " "), o)
		case "clip":
			if *sheet != "" {
				info, err := assets.ClipSheet(strings.Join(pos, " "), *sheet, 2, *at, sheetDur(*dur, rest))
				if err != nil {
					return err
				}
				fmt.Printf("contact sheet: %s\n  video: %s\nthen: mascut assets clip <same ref> --at <s> --dur <s> --id <name>\n", *sheet, info)
				return nil
			}
			e, err = lib.Clip(strings.Join(pos, " "), assets.ClipOptions{At: *at, Dur: *dur, AddOptions: o})
		case "shot":
			e, err = lib.Shot(pos[0], *selector, o)
		case "cutout":
			e, err = lib.Cutout(pos[0], o)
		case "key":
			e, err = lib.Key(pos[0], *color, o)
		}
		if err != nil {
			return err
		}
		fmt.Printf("added %q (%s, %s)\n  file:    %s\n  source:  %s\n", e.ID, e.Kind, e.Source, lib.Path(e), e.SourceURL)
		fmt.Printf("look at the file, then: mascut assets use %s <project-dir>\n", e.ID)
	case "list":
		for _, e := range lib.Find(strings.Join(pos, " ")) {
			fmt.Printf("%-28s %-6s %-10s %s\n", e.ID, e.Kind, e.Source, e.License)
		}
	case "use":
		if len(pos) < 1 {
			return errors.New("usage: mascut assets use <id> [dir]")
		}
		pr, pl, err := open(dirArg(pos[1:]))
		if err != nil {
			return err
		}
		e, ok := lib.Get(pos[0])
		if !ok {
			return fmt.Errorf("no asset %q in the library (see `mascut assets list`)", pos[0])
		}
		if pl.Assets == nil {
			pl.Assets = map[string]plan.Asset{}
		}
		a := e.Asset
		a.File = lib.Path(e)
		pl.Assets[e.ID] = a
		if err := pr.Save(pl); err != nil {
			return err
		}
		fmt.Printf("plan.assets[%q] set; reference it from a beat with \"asset\": %q\n", e.ID, e.ID)
	default:
		fmt.Println(assetsHelp)
		return fmt.Errorf("unknown assets subcommand %q", sub)
	}
	return nil
}

func add(lib *assets.Library, ref string, o assets.AddOptions) (assets.Entry, error) {
	switch {
	case strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://"):
		return lib.AddURL(ref, o)
	case fileExists(ref):
		return lib.AddFile(ref, o)
	}
	name, itemID, ok := strings.Cut(ref, ":")
	if !ok {
		return assets.Entry{}, fmt.Errorf("%q is not a provider:id, URL or file", ref)
	}
	p, err := assets.ProviderByName(name)
	if err != nil {
		return assets.Entry{}, err
	}
	r, err := p.Get(itemID)
	if err != nil {
		return assets.Entry{}, err
	}
	return lib.AddResult(r, o)
}

func parseTrim(s string) ([]float64, error) {
	a, b, ok := strings.Cut(s, "-")
	from, err1 := strconv.ParseFloat(a, 64)
	to, err2 := strconv.ParseFloat(b, 64)
	if !ok || err1 != nil || err2 != nil || to <= from {
		return nil, fmt.Errorf("--trim wants from-to seconds, e.g. 1.5-4 (got %q)", s)
	}
	return []float64{from, to}, nil
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// sheetDur is --dur only when it was given explicitly (it zooms the sheet in).
func sheetDur(d float64, args []string) float64 {
	for _, a := range args {
		if a == "--dur" || a == "-dur" || strings.HasPrefix(a, "--dur=") || strings.HasPrefix(a, "-dur=") {
			return d
		}
	}
	return 0
}
