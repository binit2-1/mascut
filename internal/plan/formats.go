package plan

import (
	"fmt"
	"sort"
	"strings"
)

// FormatSpec is an export size preset.
type FormatSpec struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	For    string `json:"for"` // where it is used
}

// Formats are the presets. "vertical" and "landscape" stay as the ids of the
// two original sizes, so older plans keep working.
var Formats = []FormatSpec{
	{ID: "vertical", Name: "Vertical 9:16", Width: 1080, Height: 1920, For: "YouTube Shorts, Instagram Reels, TikTok"},
	{ID: "landscape", Name: "Landscape 16:9", Width: 1920, Height: 1080, For: "YouTube"},
	{ID: "portrait", Name: "Portrait 4:5", Width: 1080, Height: 1350, For: "Instagram feed"},
	{ID: "square", Name: "Square 1:1", Width: 1080, Height: 1080, For: "Instagram feed, X, LinkedIn"},
}

// aliases map platform names people type to a preset id.
var aliases = map[string]string{
	"shorts": "vertical", "reels": "vertical", "tiktok": "vertical", "9:16": "vertical",
	"youtube": "landscape", "yt": "landscape", "16:9": "landscape",
	"feed": "portrait", "4:5": "portrait", "1:1": "square",
}

// LookupFormat finds a preset by id or alias.
func LookupFormat(id string) (FormatSpec, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if a, ok := aliases[id]; ok {
		id = a
	}
	for _, f := range Formats {
		if f.ID == id {
			return f, nil
		}
	}
	return FormatSpec{}, fmt.Errorf("unknown format %q (use %s)", id, FormatNames())
}

// FormatNames lists the ids and aliases for error messages and help.
func FormatNames() string {
	var ids []string
	for _, f := range Formats {
		ids = append(ids, f.ID)
	}
	var al []string
	for a := range aliases {
		al = append(al, a)
	}
	sort.Strings(al)
	return strings.Join(ids, ", ") + " (or " + strings.Join(al, ", ") + ")"
}
