#!/bin/sh

oid="$1"
case "$oid" in
    .*) ;;
    *) oid=".$oid" ;;
esac

state=/tmp/cpu_load_state

# Total CPU time used by THIS container's cgroup, in microseconds.
if [ -r /sys/fs/cgroup/cpu.stat ]; then
    usage_us=$(awk '/^usage_usec/ {print $2}' /sys/fs/cgroup/cpu.stat 2>/dev/null)
elif [ -r /sys/fs/cgroup/cpuacct/cpuacct.usage ]; then
    usage_us=$(( $(cat /sys/fs/cgroup/cpuacct/cpuacct.usage) / 1000 ))
fi
[ -n "$usage_us" ] || usage_us=0

now=$(cut -d' ' -f1 /proc/uptime)

prev_us=0
prev_t=0
if [ -r "$state" ]; then
    read prev_us prev_t < "$state"
fi
echo "$usage_us $now" > "$state"

pct=$(awk -v u="$usage_us" -v pu="$prev_us" -v t="$now" -v pt="$prev_t" '
BEGIN {
    if (pt > 0 && t > pt) printf "%.1f", ((u - pu) / 10000) / (t - pt)
    else printf "0.0"
}')

echo "$oid"
echo "string"
echo "$pct"
