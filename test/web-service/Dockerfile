FROM alpine:latest

RUN apk add --no-cache nginx net-snmp

COPY nginx.conf /etc/nginx/nginx.conf
COPY index.html /usr/share/nginx/html/index.html
COPY snmpd.conf /etc/snmp/snmpd.conf
COPY cpu_temp.sh /usr/local/bin/cpu_temp.sh
COPY cpu_load.sh /usr/local/bin/cpu_load.sh
COPY mem_usage.sh /usr/local/bin/mem_usage.sh
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN for f in /usr/local/bin/entrypoint.sh /usr/local/bin/cpu_load.sh /usr/local/bin/cpu_temp.sh /usr/local/bin/mem_usage.sh; do \
        tr -d '\r' < "$f" > "$f.tmp" && mv "$f.tmp" "$f"; \
    done \
    && chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/cpu_load.sh /usr/local/bin/cpu_temp.sh /usr/local/bin/mem_usage.sh

EXPOSE 80 161/udp

ENTRYPOINT [ "/usr/local/bin/entrypoint.sh" ]
