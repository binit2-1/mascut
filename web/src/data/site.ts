import app from "../../../gui/frontend/package.json";

/** The released version, read from the app so that the two never differ. */
export const VERSION: string = app.version;

export const REPO = "https://github.com/binit2-1/mascut";
const file = (name: string) => `${REPO}/releases/download/v${VERSION}/${name}`;

export const TITLE = "Mascut: free AI explainer video maker for Windows and Linux";
export const DESCRIPTION =
  "Mascut is a free desktop app that turns an idea, a script or your voice into a fast, funny explainer video. Edit it on a timeline, or ask your AI. Windows and Linux.";

export type System = {
  id: "windows" | "ubuntu" | "fedora" | "arch";
  name: string;
  needs: string;
  file: string;
  url: string;
  steps: { text: string; code?: string }[];
};

const deb = `mascut_${VERSION}_amd64.deb`;
const rpm = `mascut-${VERSION}-1.x86_64.rpm`;
const pkg = `mascut-${VERSION}-1-x86_64.pkg.tar.zst`;
const exe = `Mascut-${VERSION}-windows-setup.exe`;

export const SYSTEMS: System[] = [
  {
    id: "windows",
    name: "Windows",
    needs: "Windows 10 or 11, 64-bit",
    file: exe,
    url: file(exe),
    steps: [
      { text: "Download the installer and open it. It needs no administrator." },
      {
        text: "It is not signed yet, so Windows may say “Windows protected your PC”. Click More info, then Run anyway.",
      },
      { text: "Open Mascut from the Start menu. FFmpeg and speech recognition are included." },
    ],
  },
  {
    id: "ubuntu",
    name: "Ubuntu",
    needs: "Ubuntu 22.04 or newer, 64-bit",
    file: deb,
    url: file(deb),
    steps: [
      {
        text: "Download the file, then install it from the folder it is in.",
        code: `sudo apt update\nsudo apt install ./${deb}`,
      },
      {
        text: "Install Google Chrome, which exports the videos. Ubuntu’s own Chromium does not work.",
        code: "wget https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb\nsudo apt install ./google-chrome-stable_current_amd64.deb",
      },
      { text: "Open Mascut from the app menu." },
    ],
  },
  {
    id: "fedora",
    name: "Fedora",
    needs: "Fedora, 64-bit",
    file: rpm,
    url: file(rpm),
    steps: [
      {
        text: "Turn on RPM Fusion, once. Mascut exports with its FFmpeg.",
        code: 'sudo dnf install "https://mirrors.rpmfusion.org/free/fedora/rpmfusion-free-release-$(rpm -E %fedora).noarch.rpm"',
      },
      {
        text: "Download the file, then install it from the folder it is in.",
        code: `sudo dnf install --allowerasing ./${rpm} chromium`,
      },
      { text: "Open Mascut from the app menu." },
    ],
  },
  {
    id: "arch",
    name: "Arch",
    needs: "Arch Linux, 64-bit",
    file: pkg,
    url: file(pkg),
    steps: [
      {
        text: "Download the file, then install it from the folder it is in.",
        code: `sudo pacman -Syu chromium\nsudo pacman -U ${pkg}`,
      },
      { text: "Open Mascut from the app menu." },
    ],
  },
];
