#!/bin/sh

# Ensure '.' OID prefix
oid="$1"
case "$oid" in
    .*) ;;
    *) oid=".$oid" ;;
esac

# 1-minute load average as a percentage of CPU capacity.
load=$(cut -d' ' -f1 /proc/loadavg 2>/dev/null)
[ -n "$load" ] || load=0

cpus=$(grep -c '^processor' /proc/cpuinfo 2>/dev/null)
[ -n "$cpus" ] && [ "$cpus" -gt 0 ] 2>/dev/null || cpus=1

pct=$(awk -v l="$load" -v c="$cpus" 'BEGIN { printf "%.1f", (l / c) * 100 }')

echo "$oid"
echo "gauge"
echo "$pct"
