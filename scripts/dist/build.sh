#!/bin/sh
# Builds what people install: a Windows installer, and packages for Ubuntu (.deb), Fedora (.rpm) and Arch.
#   scripts/dist/build.sh [version]     -> dist/
# Needs podman, Go, pnpm, wails, curl, unzip, ImageMagick. About 2 GB on disk.
set -eu
cd "$(dirname "$0")/../.."
VERSION=${1:-$(sed -n 's/.*"productVersion": "\(.*\)".*/\1/p' gui/wails.json)}
OUT=$PWD/dist/work
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/mascut/dist
export VERSION OUT
mkdir -p "$CACHE/go"
rm -rf dist
mkdir -p "$OUT/linux/whisper" "$OUT/windows/tools/ffmpeg" "$OUT/windows/tools/whisper"

# get <address> <file> <sha256>: every helper is one known file.
get() {
	echo "$3  $CACHE/$2" | sha256sum --status -c 2>/dev/null || curl -fsSL -o "$CACHE/$2" "$1"
	echo "$3  $CACHE/$2" | sha256sum --quiet -c
}
W=https://github.com/ggml-org/whisper.cpp/releases/download/b5907
F=ffmpeg-n8.1.4-43-gfc652537fd-win64-gpl-shared-8.1
get $W/whisper-bin-ubuntu-x64.tar.gz whisper-linux.tar.gz a6199027fe5b4239c84171d2bca4c0ff44ec86a515494d5a39b237b212d429bd
get $W/whisper-bin-x64.zip whisper-win.zip ecca07b277d943e9b9f4712856a144b857271a6b333104e511e1988e80db582b
get https://github.com/BtbN/FFmpeg-Builds/releases/download/autobuild-2026-12-22-12-44/$F.zip ffmpeg-win.zip 2223d47b200556a53d591923bdf3df4f5a81ee45a0c0eb75427508779554d6c6
get https://github.com/goreleaser/nfpm/releases/download/v2.49.2/nfpm_2.49.2_Linux_x86_64.tar.gz nfpm.tar.gz 494554fc9105c0bcea5c5e8e6cb9b4ac155ff5b22f27501c9e9e8d8803ca1c15

echo "== the parts both systems share"
(cd gui/frontend && pnpm install --frozen-lockfile --silent && pnpm run build:renderer && pnpm run build) >"$OUT/frontend.log" 2>&1 || { cat "$OUT/frontend.log"; exit 1; }
podman build -q -t mascut-dist scripts/dist >/dev/null
box() { podman run --rm --security-opt label=disable --memory 5g -v "$PWD:/src" -w /src "$@"; }

echo "== Linux"
box -v "$(go env GOROOT):/usr/local/go:ro" -v "$(go env GOMODCACHE):/mod:ro" -v "$CACHE/go:/cache" \
	-e GOMODCACHE=/mod -e GOCACHE=/cache -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=local -e GOPROXY=off mascut-dist sh -euc "
	export PATH=/usr/local/go/bin:\$PATH
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags '-s -w -X main.version=$VERSION' -o dist/work/linux/mascut ./cmd/mascut
	cd gui && go build -trimpath -buildvcs=false -tags desktop,production,webkit2_41 -ldflags '-s -w' -o ../dist/work/linux/mascut-gui ."
tar xzf "$CACHE/whisper-linux.tar.gz" -C "$OUT"
for f in whisper-cli libwhisper.so.1 libggml.so.1 libggml-base.so.1; do cp -L "$OUT/whisper-bin-ubuntu-x64/$f" "$OUT/linux/whisper/"; done
cp "$OUT"/whisper-bin-ubuntu-x64/libggml-cpu-*.so "$OUT/linux/whisper/"
for s in 48 128 256 512; do magick gui/build/appicon.png -resize ${s}x$s "$OUT/linux/icon-$s.png"; done
cp scripts/dist/THIRD-PARTY.txt "$OUT/linux/"
tar xzf "$CACHE/nfpm.tar.gz" -C "$OUT" nfpm
for p in deb rpm archlinux; do "$OUT/nfpm" package -f scripts/dist/nfpm.yaml -p $p -t dist/ >/dev/null; done

echo "== Windows"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$OUT/windows/mascut.exe" ./cmd/mascut
unzip -q "$CACHE/ffmpeg-win.zip" "$F/bin/*" "$F/LICENSE.txt" -d "$OUT"
rm "$OUT/$F/bin/ffplay.exe"
mv "$OUT/$F"/bin/* "$OUT/$F/LICENSE.txt" "$OUT/windows/tools/ffmpeg/"
unzip -q "$CACHE/whisper-win.zip" -d "$OUT/whisper-win"
mv "$OUT"/whisper-win/Release/whisper-cli.exe "$OUT"/whisper-win/Release/whisper.dll "$OUT"/whisper-win/Release/ggml*.dll "$OUT/windows/tools/whisper/"
sed 's/$/\r/' scripts/dist/THIRD-PARTY.txt >"$OUT/windows/THIRD-PARTY.txt"
cp gui/build/windows/installer/wails_tools.nsh "$OUT/tools.nsh"
# Generated files do not stay in the repository.
trap 'cp "$OUT/tools.nsh" gui/build/windows/installer/wails_tools.nsh; rm -rf gui/build/windows/installer/tmp "$OUT"' EXIT
# wails writes wails_tools.nsh, the icon and the version into the program; the installer itself is made in the container.
(cd gui && wails build -platform windows/amd64 -nsis -installscope user -skipbindings -s -trimpath) >"$OUT/wails.log" 2>&1 || true
[ -f gui/build/bin/mascut-gui.exe ] || { cat "$OUT/wails.log"; exit 1; }
box -w /src/gui/build/windows/installer mascut-dist makensis -V2 -DARG_WAILS_AMD64_BINARY=../../bin/mascut-gui.exe -DWAILS_INSTALL_SCOPE=user -DREQUEST_EXECUTION_LEVEL=user project.nsi
mv gui/build/bin/mascut-gui-amd64-installer.exe "dist/Mascut-$VERSION-windows-setup.exe"

(cd dist && sha256sum -- *.exe *.deb *.rpm *.zst >SHA256SUMS && ls -lh)
