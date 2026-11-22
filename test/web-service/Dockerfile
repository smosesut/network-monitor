FROM alpine:latest

RUN apk add --no-cache nginx net-snmp

COPY nginx.conf /etc/nginx/nginx.conf
COPY index.html /usr/share/nginx/html/index.html
COPY snmpd.conf /etc/snmp/snmpd.conf
COPY cpu_temp.sh /usr/local/bin/cpu_temp.sh
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN sed -i 's/\r$//' /usr/local/bin/entrypoint.sh && chmod +x /usr/local/bin/entrypoint.sh

EXPOSE 80 161/udp

ENTRYPOINT [ "/usr/local/bin/entrypoint.sh" ]
