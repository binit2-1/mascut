#!/usr/bin/env bash
# Speed test for the desktop editor. It runs the real app on a copy of a
# project with the CPU limited to imitate a weak PC, and prints the numbers.
#
#   scripts/bench/run.sh <project-dir> [cpu-percent, default 100 = one core]
#
# It is sealed off from your desktop: a hidden virtual screen, no sound, its
# own D-Bus and runtime folder, at most 4 GB of memory, and it is stopped if it
# opens more than MAX_FILES files. (On 2026-12-22 an early version shared the
# session D-Bus; a project with 250 clips ran it out of file handles, which
# took the whole desktop session down.)
#
# WARM=1 copies the generated video previews back into <project-dir>, so later
# runs do not measure ffmpeg. Use it for generated projects only.
set -euo pipefail
cd "$(dirname "$0")/../.."
src=$(realpath "$1"); cpu=${2:-100}; max_files=${MAX_FILES:-1200}
app=$(realpath "${MASCUT_APP:-gui/build/bin/mascut-gui}")
work=$(mktemp -d); unit="mascut-bench-$$"
mkdir -p "$work/config/mascut" "$work/run"; chmod 700 "$work/run"
stop() {
  systemctl --user stop "$unit.scope" "$unit-app.scope" 2>/dev/null || true
  rm -rf "$work"
}
trap stop EXIT
mkdir "$work/project"
# Leave out renders and history: the test does not need them.
(cd "$src" && tar --exclude=./renders --exclude=./build --exclude=./.mascut/history -cf - .) | tar -xf - -C "$work/project"
printf '{"theme":"studio-dark","lastProject":"%s","recent":["%s"]}' "$work/project" "$work/project" > "$work/config/mascut/gui.json"

# A bus that can start no services. The default one starts a second KDE Wallet
# on every run, which asks for the wallet password on top of the desktop.
cat > "$work/bus.conf" <<BUS
<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:dir=$work/run</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
BUS

cat > "$work/inner.sh" <<IN
export XDG_RUNTIME_DIR="$work/run"
kwin_wayland --virtual --no-lockscreen --no-global-shortcuts --width 1600 --height 900 --socket hidden >"$work/kwin.log" 2>&1 &
for _ in \$(seq 1 50); do [ -S "$work/run/hidden" ] && break; sleep 0.1; done
[ -S "$work/run/hidden" ] || { echo "bench: hidden screen did not start"; tail -5 "$work/kwin.log"; exit 1; }
export WAYLAND_DISPLAY=hidden GDK_BACKEND=wayland XDG_CONFIG_HOME="$work/config" MASCUT_BENCH="$work/out.json" GTK_A11Y=none NO_AT_BRIDGE=1
export GST_PLUGIN_FEATURE_RANK="fakeaudiosink:MAX,pulsesink:NONE,pipewiresink:NONE,alsasink:NONE"
# Only the app gets the CPU limit; the screen is not part of a weak PC's app.
env XDG_RUNTIME_DIR="$XDG_RUNTIME_DIR" DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-}" \\
  systemd-run --user --scope --quiet --unit="$unit-app" -p CPUQuota="$cpu%" -p MemoryMax=4G -p MemorySwapMax=0 -p TasksMax=1500 \\
  env XDG_RUNTIME_DIR="$work/run" DBUS_SESSION_BUS_ADDRESS="\$DBUS_SESSION_BUS_ADDRESS" "$app"
IN
systemd-run --user --scope --quiet --unit="$unit" -p MemoryMax=2G \
  env -u DISPLAY DBUS_SYSTEM_BUS_ADDRESS="unix:path=$work/run/none" prlimit --nofile=2048 \
  dbus-run-session --config-file="$work/bus.conf" -- bash "$work/inner.sh" >"$work/log" 2>&1 &

peak=0; files=0; idle=0; seen=
for _ in $(seq 1 240); do
  sleep 0.25
  [ -s "$work/out.json" ] && break
  cg=/sys/fs/cgroup$(systemctl --user show "$unit-app.scope" -p ControlGroup --value 2>/dev/null)
  if [ -f "$cg/cgroup.procs" ] && [ "$cg" != /sys/fs/cgroup ]; then
    f=0; for p in $(cat "$cg/cgroup.procs" 2>/dev/null || true); do n=$(ls "/proc/$p/fd" 2>/dev/null | wc -l || true); f=$((f + n)); done
    [ "$f" -gt "$files" ] && files=$f
    m=$(cat "$cg/memory.current" 2>/dev/null || echo 0); [ "$m" -gt "$peak" ] && peak=$m
    if [ "$f" -gt "$max_files" ]; then echo "STOPPED: $f open files (limit $max_files)"; exit 1; fi
  fi
  now=$(grep -c '^bench:' "$work/log" || true)
  if [ "$now" != "$seen" ]; then seen=$now; idle=0; else idle=$((idle + 1)); fi
  [ "$idle" -ge 60 ] && break # stalled for 15 s
done
# Keep finished previews even when the run failed; half-written ones stay out.
if [ -n "${WARM:-}" ] && [ -d "$work/project/.mascut/preview" ]; then
  mkdir -p "$src/.mascut/preview"
  find "$work/project/.mascut/preview" -type f ! -name '*.tmp.*' ! -name 'proxy-*' -exec cp -t "$src/.mascut/preview" {} +
fi
[ -s "$work/out.json" ] || { echo "no result"; grep -v libva "$work/log" | tail -12; exit 1; }
echo "peak memory: $((peak / 1048576)) MB, most open files: $files, cpu limit: $cpu%"
grep "^bench: page error" "$work/log" | sort | uniq -c || true
cat "$work/out.json"; echo
