// Command sounds builds assets/sounds from the original files of free packs:
//
//	go run ./scripts/sounds <list.tsv> <folder with the packs> <out folder>
//
// Each line of the list: id, name, use, words, file, cut (from-to seconds or
// -), author, page. Only CC0 and public-domain files belong in it: everybody
// may share those.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/sound"
)

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: go run ./scripts/sounds <list.tsv> <packs> <out>")
	}
	list, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	packs, out := os.Args[2], os.Args[3]
	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatal(err)
	}
	var lines [][]string
	for _, l := range strings.Split(string(list), "\n") {
		if f := strings.Split(l, "\t"); len(f) == 8 {
			lines = append(lines, f)
		} else if strings.TrimSpace(l) != "" && !strings.HasPrefix(l, "#") {
			log.Fatalf("not eight columns: %s", l)
		}
	}
	es := make([]sound.Entry, len(lines))
	var wg sync.WaitGroup
	turns := make(chan struct{}, 4)
	for i, f := range lines {
		wg.Go(func() {
			turns <- struct{}{}
			defer func() { <-turns }()
			in := filepath.Join(packs, f[4])
			if from, to, ok := strings.Cut(f[5], "-"); ok && from != "" {
				part := filepath.Join(out, f[0]+".part.wav")
				defer os.Remove(part)
				if msg, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", in, "-ss", from, "-to", to, part).CombinedOutput(); err != nil {
					log.Fatalf("%s: %v: %s", in, err, msg)
				}
				in = part
			}
			length, err := sound.Prepare(in, filepath.Join(out, f[0]+".flac"))
			if err != nil {
				log.Fatal(err)
			}
			es[i] = sound.Entry{ID: f[0], Name: f[1], Use: f[2], Words: strings.Fields(f[3]), Len: length, Author: f[6], License: "CC0", Source: f[7]}
		})
	}
	wg.Wait()
	data, _ := json.MarshalIndent(es, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "sounds.json"), append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(es), "sounds in", out)
}
