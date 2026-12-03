#!/bin/sh

oid="$1"
case "$oid" in
    .*) ;;
    *) oid=".$oid" ;;
esac

used=""
limit=""

if [ -r /sys/fs/cgroup/memory.current ]; then                 # cgroup v2
    used=$(cat /sys/fs/cgroup/memory.current)
    limit=$(cat /sys/fs/cgroup/memory.max 2>/dev/null)
elif [ -r /sys/fs/cgroup/memory/memory.usage_in_bytes ]; then # cgroup v1
    used=$(cat /sys/fs/cgroup/memory/memory.usage_in_bytes)
    limit=$(cat /sys/fs/cgroup/memory/memory.limit_in_bytes 2>/dev/null)
fi

if [ -z "$limit" ] || [ "$limit" = "max" ]; then
    limit=$(awk '/^MemTotal:/ {printf "%.0f", $2 * 1024}' /proc/meminfo)
fi

pct=$(awk -v u="$used" -v m="$limit" 'BEGIN {
    if (m > 0 && u != "") printf "%.3f", (u / m) * 100
    else printf "0.000"
}')

echo "$oid"
echo "string"
echo "$pct"
