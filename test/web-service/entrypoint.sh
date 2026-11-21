#!/bin/sh
set -e

# SNMP in background
snmpd -f -Lo -C -c /etc/snmp/snmpd.conf &

# nginx in foreground (PID 1)
exec nginx -g 'daemon off;'
