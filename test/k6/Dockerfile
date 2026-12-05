FROM grafana/k6:latest

# needed for setting k6 udp:161
USER root
RUN apk add --no-cache net-snmp

COPY snmpd.conf /etc/snmp/snmpd.conf
COPY cpu_load.sh /usr/local/bin/cpu_load.sh
COPY mem_usage.sh /usr/local/bin/mem_usage.sh
COPY entrypoint.sh /entrypoint.sh
RUN for f in /entrypoint.sh /usr/local/bin/cpu_load.sh /usr/local/bin/mem_usage.sh /etc/snmp/snmpd.conf; do \
        tr -d '\r' < "$f" > "$f.tmp" && mv "$f.tmp" "$f"; \
    done \
    && chmod +x /entrypoint.sh /usr/local/bin/cpu_load.sh /usr/local/bin/mem_usage.sh

ENTRYPOINT [ "/entrypoint.sh" ]
