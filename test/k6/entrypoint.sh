#!/bin/sh
set -e

rm -f /tmp/cpu_load_state # clears cpu load state so we dont get a false max_int % cpu usage

snmpd -f -Lo -C -c /etc/snmp/snmpd.conf &

exec k6 "$@"
