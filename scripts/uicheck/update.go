package main

import (
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/update"
)

// newerVersion checks the note about a newer Mascut and its switch.
func newerVersion(u *user, url string) {
	check(u.c.Navigate(url + "/?update#projects"))
	u.wait(`!!document.querySelector(".update-notice")`)
	said := u.js(`document.querySelector(".update-notice").innerText`)
	u.expect("the start screen says that a newer version is out", strings.Contains(said, "Mascut 99.1.0 is out") && strings.Contains(said, "Any AI agent"))
	u.shot("newer-version")
	u.js(`(()=>{const old=window.runtime;window.runtime=new Proxy(old,{get:(t,k)=>k==="BrowserOpenURL"?(x)=>{window.__opened=x}:t[k]})})()`)
	u.click(button("See and download"))
	u.expect("the button opens the download page", strings.HasSuffix(u.js(`window.__opened`), "/releases/tag/v99.1.0"))
	u.click(`document.querySelector(".update-skip")`)
	time.Sleep(300 * time.Millisecond)
	u.expect("it can be put away for this version", u.js(`!document.querySelector(".update-notice")`) == "true" && update.Load().Skip == "99.1.0")
	check(update.Skip(""))
	check(u.c.Navigate(url + "/?update2#settings"))
	u.wait(`!!document.querySelector(".update-switch input")`)
	time.Sleep(300 * time.Millisecond) // the colour themes above it load
	u.js(`document.querySelector(".update-switch").scrollIntoView()`)
	u.click(`document.querySelector(".update-switch input")`)
	time.Sleep(300 * time.Millisecond)
	u.expect("it can be switched off in Preferences", update.Load().Off)
	u.wait(`document.querySelectorAll(".agents li").length>0`)
	u.expect("the agents on this computer are listed", strings.Contains(u.js(`document.querySelector(".agents").innerText`), "Claude"))
	u.shot("preferences")
	u.js(`document.querySelector(".agents").scrollIntoView({block:"start"})`)
	time.Sleep(6 * time.Second) // Antigravity lists its models
	u.shot("updates-in-preferences")
	check(u.c.Navigate(url + "/?update3#projects"))
	time.Sleep(700 * time.Millisecond)
	u.expect("then nothing is shown", u.js(`!document.querySelector(".update-notice")`) == "true")
	u.expect("the logo is there", u.js(`(()=>{const m=document.querySelector(".home-logo img");return m.complete&&m.naturalWidth>0})()`) == "true")
	check(u.c.Call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 860, "height": 560, "deviceScaleFactor": 1, "mobile": false}, nil))
	time.Sleep(300 * time.Millisecond)
	u.expect("the logo fits in the smallest window", u.js(`document.querySelector(".home-logo .logo-word").getBoundingClientRect().right<=document.querySelector(".home-actions").getBoundingClientRect().right`) == "true")
	u.shot("small-window")
	check(u.c.Call("Emulation.clearDeviceMetricsOverride", map[string]any{}, nil))
	u.js(`document.documentElement.dataset.theme="light"`)
	time.Sleep(300 * time.Millisecond)
	u.shot("light")
}
