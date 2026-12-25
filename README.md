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

## Contribute

Setup for Ubuntu, Fedora and Arch, how the code is organised, and how to send a change: [CONTRIBUTING.md](CONTRIBUTING.md).

Commands and everything else: [docs/GUIDE.md](docs/GUIDE.md)

## Licence

[MIT](LICENSE). The Mascut name, logo and the character Binit, and files by other people, [are not part of it](CONTRIBUTING.md#licence).
