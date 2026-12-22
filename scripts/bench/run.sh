#!/usr/bin/env bash
# Speed test for the desktop editor. It runs the real app on a copy of a
# project with the CPU limited to imitate a weak PC, and prints the numbers.
#
#   scripts/bench/run.sh <project-dir> [cpu-percent, default 100 = one core]
#
# WARM=1 copies the generated video previews back into <project-dir>, so later
# runs do not measure ffmpeg. Use it for the generated heavy project only.
# The app may use at most 4 GB, so a bad build cannot slow down the computer.
# Your own settings and project are not touched. It runs on a hidden virtual
# screen (KWin) and without sound, so nothing shows up on your desktop.
set -euo pipefail
cd "$(dirname "$0")/../.."
src=$(realpath "$1"); cpu=${2:-100}
app=${MASCUT_APP:-gui/build/bin/mascut-gui}
work=$(mktemp -d); cp -r "$src" "$work/project"; mkdir -p "$work/config/mascut"
printf '{"theme":"studio-dark","lastProject":"%s","recent":["%s"]}' "$work/project" "$work/project" > "$work/config/mascut/gui.json"
unit="mascut-bench-$$"
# The hidden screen is outside the CPU limit, like a real desktop would be.
screen="mascut-bench-$$"
kwin_wayland --virtual --no-lockscreen --no-global-shortcuts --width 1600 --height 900 --socket "$screen" >"$work/kwin.log" 2>&1 &
kwin=$!
trap 'kill $kwin 2>/dev/null; rm -rf "$work"' EXIT
for _ in $(seq 1 50); do [ -S "$XDG_RUNTIME_DIR/$screen" ] && break; sleep 0.1; done
[ -S "$XDG_RUNTIME_DIR/$screen" ] || { echo "hidden screen did not start"; tail -5 "$work/kwin.log"; exit 1; }
systemd-run --user --scope --quiet --unit="$unit" -p CPUQuota="$cpu%" -p MemoryMax=4G -p MemorySwapMax=0 \
  env -u DISPLAY XDG_CONFIG_HOME="$work/config" MASCUT_BENCH="$work/out.json" \
  GST_PLUGIN_FEATURE_RANK="fakeaudiosink:MAX,pulsesink:NONE,pipewiresink:NONE,alsasink:NONE" \
  WAYLAND_DISPLAY="$screen" GDK_BACKEND=wayland "$app" >"$work/log" 2>&1 &
peak=0
for _ in $(seq 1 90); do
  sleep 1
  [ -s "$work/out.json" ] && break
  now=$(grep -c '^bench:' "$work/log" || true)
  if [ "$now" != "${seen:-}" ]; then seen=$now; idle=0; else idle=$((${idle:-0} + 1)); fi
  [ "$idle" -ge 16 ] && break # stalled
  m=$(systemctl --user show "$unit.scope" -p MemoryCurrent --value 2>/dev/null || echo 0)
  [[ "$m" =~ ^[0-9]+$ ]] && [ "$m" -gt "$peak" ] && peak=$m
done
[ -s "$work/out.json" ] || { echo "no result"; grep "^bench:" "$work/log" || tail -5 "$work/log"; systemctl --user stop "$unit.scope"; exit 1; }
if [ -n "${WARM:-}" ]; then mkdir -p "$src/.mascut"; cp -r "$work/project/.mascut/preview" "$src/.mascut/"; fi
sleep 1; systemctl --user stop "$unit.scope" 2>/dev/null || true
echo "peak memory: $((peak / 1048576)) MB, cpu limit: $cpu%"
grep "^bench:" "$work/log" | tr "\n" " "; echo
cat "$work/out.json"; echo
