<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo-dark.png">
    <img src="docs/brand/logo.png" alt="Mascut" width="360">
  </picture>
</h1>

Give it an idea, a script or your own voice, and it makes a fast, funny explainer video that you can edit by hand or by asking your AI.

https://github.com/user-attachments/assets/5ecc0d4c-c07c-4354-96a8-b80f7c2b7f6d

## Install

Download the file for your system from the **[latest release](https://github.com/binit2-1/mascut/releases/latest)**.

**Windows 10/11:** open `Mascut-<version>-windows-setup.exe`. It is not signed yet: click **More info**, then **Run anyway**.

**Ubuntu 22.04+** (also needs [Google Chrome](https://www.google.com/chrome/)):

```bash
sudo apt install ./mascut_<version>_amd64.deb
```

**Fedora:**

```bash
sudo dnf install "https://mirrors.rpmfusion.org/free/fedora/rpmfusion-free-release-$(rpm -E %fedora).noarch.rpm"
sudo dnf install --allowerasing ./mascut-<version>-1.x86_64.rpm chromium
```

**Arch:**

```bash
sudo pacman -Syu chromium
sudo pacman -U mascut-<version>-1-x86_64.pkg.tar.zst
```

Then open **Mascut** from your app menu. To connect your AI (Claude, Codex, Antigravity or OpenCode), or if something does not work, see [INSTALL.md](INSTALL.md).

## Local setup

You need Go 1.26+, Node.js 22.19+, pnpm, FFmpeg, Chrome or Chromium, and the [Wails](https://wails.io/docs/gettingstarted/installation) CLI. On Linux also the GTK 3 and WebKitGTK 4.1 development packages.

```bash
git clone https://github.com/binit2-1/mascut.git
cd mascut
make gui        # the app: gui/build/bin/mascut-gui
make install    # the mascut command, and the skill for your AI agent
```

Commands and everything else: [docs/GUIDE.md](docs/GUIDE.md)
