# Contributing to Mascut

Thank you for helping. Bug reports, ideas, documentation and code are all welcome.

- **Found a bug?** [Open an issue](https://github.com/binit2-1/mascut/issues). Say what you did, what happened, your system, and what `mascut version` prints. Look through logs and projects for keys and private files before you attach them.
- **Have an idea?** Open an issue before you write a lot of code, so nobody works for nothing.
- **Small fix?** Send a pull request straight away.

## Set up your computer

You need Go 1.26 or newer, Node.js 22.19 or newer, pnpm, FFmpeg, Chrome or Chromium, and the GTK 3 and WebKitGTK 4.1 development files. Do the part for your system, then [build it](#build-it).

### Ubuntu 22.04 or newer

Ubuntu's own Go and Node.js are too old, so these come from their makers. Ubuntu's Chromium is a snap that may not read Mascut's files, so use Google Chrome.

```bash
sudo apt update
sudo apt install -y build-essential git curl ffmpeg libgtk-3-dev libwebkit2gtk-4.1-dev gstreamer1.0-plugins-good
# Go
curl -fsSLO https://go.dev/dl/go1.26.2.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.26.2.linux-amd64.tar.gz
export PATH="$PATH:/usr/local/go/bin"
# Node.js and pnpm
curl -fsSL https://deb.nodesource.com/setup_24.x | sudo -E bash -
sudo apt install -y nodejs
sudo npm install -g pnpm@10.33.0
# Google Chrome
curl -fsSLO https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb
sudo apt install -y ./google-chrome-stable_current_amd64.deb
```

### Fedora

Mascut exports with the FFmpeg from [RPM Fusion](https://rpmfusion.org). Fedora's own `ffmpeg-free` cannot write the videos.

```bash
sudo dnf install -y "https://mirrors.rpmfusion.org/free/fedora/rpmfusion-free-release-$(rpm -E %fedora).noarch.rpm"
sudo dnf install -y --allowerasing git make gcc-c++ golang nodejs24 pnpm ffmpeg chromium gtk3-devel webkit2gtk4.1-devel gstreamer1-plugins-good
```

### Arch

```bash
sudo pacman -Syu --needed --noconfirm base-devel git go nodejs pnpm ffmpeg chromium gtk3 webkit2gtk-4.1 gst-plugins-good
```

### Other systems

- **Another Linux:** install the same things under the names your distribution uses. WebKitGTK has to be version **4.1**, not 4.0 or 6.0.
- **Windows:** the installer is built on Linux with `make dist`. Working on Mascut from Windows itself is untested. If you get it going, a pull request with the steps is very welcome.
- **macOS:** not supported yet.

## Build it

[Fork the repository](https://github.com/binit2-1/mascut/fork) to send changes later, and clone your fork instead.

```bash
git clone https://github.com/binit2-1/mascut.git
cd mascut
export PATH="$PATH:$(go env GOPATH)/bin"
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
make gui      # the app: gui/build/bin/mascut-gui
make build    # the command: bin/mascut
make check    # format, vet, all tests, and the frontend's linter
```

Run `make gui` first: the Go code contains the built frontend, so the checks need it.
Put both `export PATH` lines you used into `~/.bashrc` or `~/.zshrc`, or the next terminal will not find Go or Wails.

Try it, without any key or AI account:

```bash
./gui/build/bin/mascut-gui
./bin/mascut make testdata/demo/narration.wav testdata/demo/script.txt -o demo.mp4
```

The second one downloads a listening model the first time (141 MB).

## While you work

| Command | What it does |
|---|---|
| `make gui-dev` | The app, reloading while you edit the frontend |
| `make fmt` | Formats Go and TypeScript |
| `make check` | Everything that must pass before a pull request |
| `make renderer` | Builds `assets/renderer` again. Needed after a change in `gui/frontend/src/renderer`; commit the result |
| `make golden-update` | Accepts a wanted change in what the compiler writes. Look at the difference before you commit it |
| `make install` | Your build as the `mascut` command, and its skill for your AI agents |

| Folder | What is in it |
|---|---|
| `cmd/mascut` | The commands. Thin: they read the options and call `internal` |
| `internal` | Everything Mascut can do, with its tests |
| `gui`, `gui/frontend` | The desktop app (Wails), and its React frontend |
| `templates` | The skill and guides that AI agents read |
| `themes`, `assets` | Colours, caption styles, fonts, sounds, the built renderer |
| `web` | The website. It has [its own README](web/README.md) |

More: [docs/GUIDE.md](docs/GUIDE.md) for every command, [DESIGNS.md](DESIGNS.md) for how the app looks and behaves, and [DECISIONS.md](DECISIONS.md) for why things are the way they are.

## What a change should look like

- **By hand and by agent.** A new feature works in the app *and* as a command, and the skill in `templates` mentions it. Put the logic into one function in `internal` that both call.
- **The frontend never writes `plan.json`.** It sends edits to Go, so that undo works and agents can work on the same project.
- **Tests** for new behaviour and for every fixed bug. They must pass without keys and without an internet connection.
- **Keep it light.** Ask first before adding a dependency.
- **Add a line to `DECISIONS.md`** if somebody could later ask "why is it like this?".
- **Leave the version number alone.** It changes with a release, see [RELEASING.md](RELEASING.md).
- **Nothing private:** no keys, no recordings of people, no pictures or music without a licence that allows them here.

## Send it

1. Make a branch: `git switch -c short-name`
2. Run `make fmt` and `make check`.
3. Write in the pull request what changes for the person using Mascut, and how you tested it, with your system. A picture or a short clip helps for anything visible.
4. One topic per pull request.

Used an AI? That is fine. Read and test what it wrote before you send it.

## Licence

Mascut is under the [MIT licence](LICENSE). By sending a change you agree that it is published under the same licence, and confirm that you may do that.

These parts of the repository are **not** under MIT:

| What | Its terms |
|---|---|
| The Mascut name and logo (`docs/brand`, the app icons) and the character Binit (`web/public/binit`, and where it appears in videos and pictures) | All rights reserved. You may use them to talk about Mascut, not as the face of something else |
| Fonts in `assets/fonts` and `web/src/fonts` | The licence file next to them |
| `assets/vendor/gsap.min.js` | [GSAP's standard licence](https://gsap.com/standard-license) |
| `web/src/stageshow` | MIT, by Benji Taylor: `web/src/stageshow/LICENSE` |
| `videos/library` | Each file's source and licence are in `manifest.json` |
