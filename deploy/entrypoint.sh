#!/bin/sh
set -e

# Start SNMP agent in background
snmpd -f -Lo -C -c /etc/snmp/snmpd.conf &

# Run our service in foreground, forwards CLI args
exec ./network-monitor "$@"
