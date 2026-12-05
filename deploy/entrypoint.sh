#!/bin/sh
set -e

# Clear CPU load state to prevent ininite CPU usage reporting on startup
rm -f /tmp/cpu_load_state

# Start SNMP agent in background
snmpd -f -Lo -C -c /etc/snmp/snmpd.conf &

# Run our service in foreground, forwards CLI args
exec ./network-monitor "$@"
