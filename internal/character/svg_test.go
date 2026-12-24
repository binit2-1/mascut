package character

import (
	"strings"
	"testing"
)

func TestCleanKeepsOnlyTheDrawing(t *testing.T) {
	view, defs, units, err := Clean([]byte(`<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY x "y">]>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 100 200" onload="alert(1)">
<script>alert(2)</script>
<style>@import url(http://evil.example/a.css); .a{fill:red;background:url(http://evil.example)} #b{stroke:#00f}</style>
<defs><linearGradient id="g"><stop offset="0" stop-color="red" onclick="x()"/></linearGradient><path id="leaf" d="M0 0L5 5"/></defs>
<g id="arm" transform="translate(5 5)" fill="url(#g)">
 <path class="a" id="b" d="M0 0L10 10" onclick="alert(3)" style="fill:url(javascript:alert(4))"/>
 <rect width="5" height="5"/>
</g>
<a href="javascript:alert(5)"><circle r="3"/></a>
<image href="http://evil.example/p.png" width="5" height="5"/>
<image xlink:href="data:image/png;base64,AAAA" width="5" height="5"/>
<image href="data:image/svg+xml;base64,AAAA" width="5" height="5"/>
<use xlink:href="#leaf" x="7"/><use href="http://evil.example/#x"/>
<foreignObject><iframe src="http://evil.example"/></foreignObject>
<animate attributeName="href" to="javascript:alert(6)"/>
<path d="M0 0" fill="url(http://evil.example/#a)" display="none"/>
</svg>`), "c-")
	if err != nil {
		t.Fatal(err)
	}
	all := defs
	for _, u := range units {
		all += u.SVG
	}
	for _, bad := range []string{"script", "alert", "evil", "on", "iframe", "animate", "style", "import"} {
		if bad == "on" {
			if strings.Contains(all, "onclick") || strings.Contains(all, "onload") {
				t.Errorf("a handler got through: %s", all)
			}
			continue
		}
		if strings.Contains(all, bad) {
			t.Errorf("%q got through: %s", bad, all)
		}
	}
	if view != [4]float64{0, 0, 100, 200} || !strings.Contains(defs, `id="c-g"`) {
		t.Errorf("view %v defs %s", view, defs)
	}
	if u := units[0]; u.Label != "arm/b" || !strings.Contains(u.SVG, "translate(5 5)") || !strings.Contains(u.SVG, `fill="red"`) || !strings.Contains(u.SVG, "#00f") {
		t.Errorf("the first shape: %+v", u)
	}
	if !strings.Contains(units[1].SVG, "url(#c-g)") {
		t.Errorf("a shape has the paint of its group: %+v", units[1])
	}
	if !strings.Contains(all, "data:image/png") || !strings.Contains(all, "translate(7,0)") {
		t.Errorf("pictures inside the file and copies stay: %s", all)
	}
	for _, s := range []string{"", "<html/>", "<svg><text>hi</text></svg>", "<svg><path"} {
		if _, _, _, err := Clean([]byte(s), ""); err == nil {
			t.Errorf("%q is not a drawing", s)
		}
	}
	f, err := Fragment(`<path d="M0 0"/><script>x</script><image href="data:image/png;base64,AAAA"/><circle r="2" onclick="x"/>`)
	if err != nil || f != `<path d="M0 0"/><circle r="2"/>` {
		t.Errorf("%q %v", f, err)
	}
}

func TestSvgIn(t *testing.T) {
	got, err := svgIn("Here it is:\n```svg\n<svg viewBox=\"0 0 1 1\"><g/></svg>\n```")
	if err != nil || got != `<svg viewBox="0 0 1 1"><g/></svg>` {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := svgIn("I cannot draw."); err == nil {
		t.Fatal("an answer without a drawing was taken")
	}
}
