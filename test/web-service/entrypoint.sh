#!/bin/sh
set -e

# Clear CPU load state to prevent ininite CPU usage reporting on startup
rm -f /tmp/cpu_load_state

# SNMP in background
snmpd -f -Lo -C -c /etc/snmp/snmpd.conf &

# nginx in foreground (PID 1)
exec nginx -g 'daemon off;'
