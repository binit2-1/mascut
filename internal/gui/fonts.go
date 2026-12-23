package gui

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
)

type FontImport struct {
	Font string     `json:"font"`
	Edit EditResult `json:"edit"`
}

func (s *Service) ImportFont(dir, revision, file string, target plan.Ref) (FontImport, error) {
	if file == "" {
		return FontImport{}, nil
	}
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32<<20 {
		return FontImport{}, fmt.Errorf("choose a font file under 32 MB")
	}
	font, err := os.Open(file)
	if err != nil {
		return FontImport{}, err
	}
	defer font.Close()
	data, err := io.ReadAll(io.LimitReader(font, (32<<20)+1))
	if err != nil {
		return FontImport{}, err
	}
	ext := strings.ToLower(filepath.Ext(file))
	signature := map[string][]byte{
		".ttf": {0, 1, 0, 0}, ".otf": []byte("OTTO"),
		".woff": []byte("wOFF"), ".woff2": []byte("wOF2"),
	}[ext]
	if len(signature) == 0 || len(data) < 12 || len(data) > 32<<20 || !bytes.HasPrefix(data, signature) {
		return FontImport{}, fmt.Errorf("choose a valid TTF, OTF, WOFF or WOFF2 font")
	}
	family := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	if scan, err := exec.LookPath("fc-scan"); err == nil {
		b, err := proc.Command(scan, "--format", "%{family[0]}\t%{style[0]}\n", file).Output()
		if err != nil {
			return FontImport{}, fmt.Errorf("could not read the selected font")
		}
		line, _, _ := strings.Cut(string(b), "\n")
		name, style, _ := strings.Cut(line, "\t")
		if strings.TrimSpace(name) != "" {
			family = name
			if style != "" && style != "Regular" {
				family += " " + style
			}
		}
	}
	hash := sha256.Sum256(data)
	id := fmt.Sprintf("font-%x", hash[:12])
	var result FontImport
	edit, err := s.changePlan(dir, revision, func(p *plan.Plan) (plan.Ref, error) {
		if p.Fonts.Library == nil {
			p.Fonts.Library = make(map[string]plan.Font)
		}
		rel := filepath.Join("fonts", id+ext)
		if err := os.MkdirAll(filepath.Join(dir, "fonts"), 0o755); err != nil {
			return plan.Ref{}, err
		}
		if err := os.WriteFile(filepath.Join(dir, rel), data, 0o644); err != nil {
			return plan.Ref{}, err
		}
		p.Fonts.Library[id] = plan.Font{Family: family, File: filepath.ToSlash(rel)}
		op := "set"
		if target.Kind == "caption" {
			op = "caption-font"
		} else if target.Kind != "shot" && target.Kind != "overlay" {
			return plan.Ref{}, fmt.Errorf("select text to apply a font")
		}
		return p.Apply(plan.Edit{Op: op, Ref: target, Field: "typeface", Value: fmt.Appendf(nil, "%q", id)})
	})
	if err != nil {
		return FontImport{}, err
	}
	result.Font, result.Edit = id, edit
	return result, nil
}
