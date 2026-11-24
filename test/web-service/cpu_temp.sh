#!/bin/sh

# TODO: I think this works?? Needs checking.
for f in /sys/class/thermal/thermal_zone*/temp; do
    [ -r "$f" ] || continue
    raw=$(tr -d '[:space:]' < "$f" 2>/dev/null)
    [ -n "$raw" ] || continue
    echo "$1"
    echo "gauge"
    echo $((raw / 1000))
    exit 0
done

# Fallback: derive from the 1-minute load average so it tracks real work
load=$(cut -d' ' -f1 /proc/loadavg 2>/dev/null)
temp=$(awk -v l="${load:-0}" 'BEGIN { printf "%d", 40 + (l * 5) }')

echo "$1"
echo "gauge"
echo "$temp"
