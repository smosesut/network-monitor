#!/bin/sh

oid="$1"
case "$oid" in
    .*) ;;
    *) oid=".$oid" ;;
esac

for f in /sys/class/thermal/thermal_zone*/temp; do
    [ -r "$f" ] || continue
    raw=$(tr -d '[:space:]' < "$f" 2>/dev/null)
    [ -n "$raw" ] || continue
    echo "$oid"
    echo "gauge"
    echo $((raw / 1000))
    exit 0
done

# No thermal info
echo "$oid"
echo "null"
echo "null"
