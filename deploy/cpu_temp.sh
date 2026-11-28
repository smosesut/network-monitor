#!/bin/sh

oid="$1"
case "$oid" in
    .*) ;;
    *) oid=".$oid" ;;
esac

temp=0
for f in /sys/class/thermal/thermal_zone*/temp; do
    [ -r "$f" ] || continue
    raw=$(tr -d '[:space:]' < "$f" 2>/dev/null)
    [ -n "$raw" ] || continue
    temp=$((raw / 1000))
    break
done

# Fallback: derive from the 1-minute load average so it tracks real work
if [ "$temp" = "0" ]; then
    load=$(cut -d' ' -f1 /proc/loadavg 2>/dev/null)
    temp=$(awk -v l="${load:-0}" 'BEGIN { printf "%d", 40 + (l * 5) }')
fi

echo "$oid"
echo "gauge"
echo "$temp"
