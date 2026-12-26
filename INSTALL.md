# Installing Mascut

Get the file for your system from the [releases page](https://github.com/binit2-1/mascut/releases), or build all four with `make dist`.

| System | File |
|---|---|
| [Windows 10 or 11](#windows) | `Mascut-<version>-windows-setup.exe` |
| [Ubuntu 22.04 or newer](#ubuntu) | `mascut_<version>_amd64.deb` |
| [Fedora](#fedora) | `mascut-<version>-1.x86_64.rpm` |
| [Arch](#arch) | `mascut-<version>-1-x86_64.pkg.tar.zst` |

All are for 64-bit Intel and AMD computers. In the commands below, replace `<version>` with the one in your file's name.
You get the app **Mascut** and the command `mascut`.

## Windows

1. Double-click `Mascut-<version>-windows-setup.exe`.
2. The file is not signed yet, so Windows may show "Windows protected your PC". Click **More info**, then **Run anyway**.
3. Click through the installer. It needs no administrator. If your Windows lacks WebView2 (most have it), it downloads it from Microsoft.
4. Open **Mascut** from the Start menu or the desktop.

FFmpeg and speech recognition are included. Videos are exported with Chrome, or with Edge if there is no Chrome.
To use the command, open a **new** terminal and type `mascut version`.

**Remove it:** Settings, Apps, Installed apps, Mascut, Uninstall.

## Ubuntu

1. Open a terminal in the folder with the file and install it (the `./` matters):
   ```bash
   sudo apt update
   sudo apt install ./mascut_<version>_amd64.deb
   ```
2. Install Google Chrome, which exports the videos. Ubuntu's own Chromium does not work: it is a snap and may not read Mascut's files.
   ```bash
   wget https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb
   sudo apt install ./google-chrome-stable_current_amd64.deb
   ```
3. Open **Mascut** from the app menu, or type `mascut-gui`.

**Remove it:** `sudo apt remove mascut`

## Fedora

1. Turn on [RPM Fusion](https://rpmfusion.org), once. Mascut exports with its FFmpeg; Fedora's own `ffmpeg-free` cannot write the videos.
   ```bash
   sudo dnf install "https://mirrors.rpmfusion.org/free/fedora/rpmfusion-free-release-$(rpm -E %fedora).noarch.rpm"
   ```
2. Install the file, from the folder it is in. `--allowerasing` lets it replace `ffmpeg-free`:
   ```bash
   sudo dnf install --allowerasing ./mascut-<version>-1.x86_64.rpm
   ```
3. Install a browser to export the videos, unless you have Chrome or Chromium:
   ```bash
   sudo dnf install chromium
   ```
4. Open **Mascut** from the app menu, or type `mascut-gui`.

**Remove it:** `sudo dnf remove mascut`

## Arch

1. Install the file:
   ```bash
   sudo pacman -Syu
   sudo pacman -U mascut-<version>-1-x86_64.pkg.tar.zst
   ```
2. Install a browser to export the videos, unless you have Chrome or Chromium:
   ```bash
   sudo pacman -S chromium
   ```
3. Open **Mascut** from the app menu, or type `mascut-gui`.

**Remove it:** `sudo pacman -R mascut`

## Connect your AI

Mascut uses an AI agent on your computer, with the account you already have. It needs no key, and never sees your password.
You need one of them for everything the AI writes: scripts, shot plans, changes in the chat. Editing by hand and exporting work without.

1. Install one:

   | | Windows (PowerShell) | Ubuntu, Fedora, Arch | Sign in |
   |---|---|---|---|
   | Claude Code | `irm https://claude.ai/install.ps1 \| iex` | `curl -fsSL https://claude.ai/install.sh \| bash` | `claude auth login` |
   | Codex (needs [Node.js](https://nodejs.org)) | `npm install -g @openai/codex` | `npm install -g @openai/codex` | `codex login` |
   | Antigravity (Google) | `irm https://antigravity.google/cli/install.ps1 \| iex` | `curl -fsSL https://antigravity.google/cli/install.sh \| bash` | `agy` |
   | OpenCode (has free models) | `npm install -g opencode-ai` | `curl -fsSL https://opencode.ai/install \| bash` | not needed for free models |

2. Restart Mascut. **Preferences → AI agents** shows what it found, and `mascut agents` says the same in a terminal.
   - **Already signed in** there? Then it is connected, with nothing else to do.
   - **Not signed in?** Click **Sign in** there or in the **AI** tab of a project, or type the command from the table.
3. Choose it where it says **Made with** when you create a video.

**Which model?** Mascut picks a strong one for planning and a small one for quick checks. Change that in Preferences, or with
`mascut agents models antigravity` and `mascut agents use antigravity --main MODEL --quick MODEL`. A model that cannot look at
pictures still makes videos, but it chooses them by their titles and cannot check the finished frames.

**OpenCode's free models** have a daily limit, change often, and some makers may use what you send to improve them. Mascut never
picks a model that costs money by itself.

**Another agent?** Describe it in a small file `~/.config/mascut/agents/<name>.json` (on Windows `%AppData%\mascut\agents`):

```json
{"name": "My Agent", "command": ["myagent", "run"], "prompt": "stdin", "model": ["--model"], "image": ["--image"], "answer": "result.text"}
```

`prompt` is `stdin` or `argument`. `image` is the option before a picture, left out if it cannot see. `answer` says where the text
is in its JSON output, left out if it prints plain text. Mascut keeps the four agents above away from your files and commands
itself. For your own, put the options that do this into `command`.

**The other way round**, so that you can ask your agent in a terminal to "make a video about …", run this once:

```bash
mascut skill install --global
```

If you install another agent later, run it again. After that, the app keeps the skill up to date.

## Good to know

- **First recording:** Mascut downloads a listening model once (141 MB for English, 465 MB for other languages). If the connection breaks, try again and it carries on.
- **First talking character:** it downloads Rhubarb Lip Sync once.
- **Voices and picture sources:** add your own keys in the app under **Preferences**, **Connections**. All are optional; you can use your own recording.
- **Clips from YouTube** need yt-dlp, and it has to be recent:
  - Windows: `winget install yt-dlp.yt-dlp`
  - Ubuntu: `sudo apt install pipx && pipx install yt-dlp` (the one from `apt` is too old)
  - Fedora: `sudo dnf install yt-dlp`
  - Arch: `sudo pacman -S yt-dlp`
- **Pictures and clips of a program or your screen** (Linux). Ubuntu and Fedora install what programs need together with Mascut; the rest is optional. Websites and your own web projects need nothing extra:
  - Ubuntu: `sudo apt install xvfb xdotool gstreamer1.0-tools gstreamer1.0-pipewire`
  - Fedora: `sudo dnf install xorg-x11-server-Xvfb xdotool pipewire-gstreamer`
  - Arch: `sudo pacman -S xorg-server-xvfb xdotool gst-plugin-pipewire`
- **The free local voice** is the only part that needs Node.js and [uv](https://docs.astral.sh/uv/). Mascut shows the command to set it up.
- **Update:** install the newer file over the old one. Your videos, characters and settings stay.

## If something does not work

| What you see | What to do |
|---|---|
| "Chrome or Chromium not found" | Install Google Chrome. If it is in an unusual place, set `MASCUT_CHROME` to its full path. |
| "Claude is not installed on this computer", but it is | Restart Mascut. If it stays, type `mascut-gui` in the terminal where `claude` works. |
| "Mascut needs yt-dlp" | See above, then restart Mascut. |
| `mascut` is not found on Windows | Open a new terminal: old ones do not know it yet. |
| `apt` says "Unsupported file" or "Unable to locate package" | Write `./` before the file name, in the folder where the file is. |

**Check a download** (optional): `sha256sum -c SHA256SUMS --ignore-missing` on Linux, `Get-FileHash <file>` in PowerShell, compared with `SHA256SUMS`.

**What stays after removing it:** your characters, saved media, downloaded models and settings.
Delete these folders if you want them gone too. **Your own characters are in the first one.**
- Linux: `~/.local/share/mascut`, `~/.cache/mascut`, `~/.config/mascut`
- Windows: `%USERPROFILE%\.local\share\mascut`, `%LocalAppData%\mascut`, `%AppData%\mascut`
