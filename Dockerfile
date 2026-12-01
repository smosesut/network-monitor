# Docker image for the network-monitor application.

# Stage 1
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN GOOS=linux go build -o /network-monitor ./cmd/.

# Stage 2
FROM alpine:latest

RUN apk add ca-certificates net-snmp

WORKDIR /root

COPY --from=builder /network-monitor .
# Ensure web assets are available to server
COPY --from=builder /app/web ./web

COPY deploy/snmpd.conf /etc/snmp/snmpd.conf
COPY deploy/cpu_temp.sh /usr/local/bin/cpu_temp.sh
COPY deploy/cpu_load.sh /usr/local/bin/cpu_load.sh
COPY deploy/mem_usage.sh /usr/local/bin/mem_usage.sh
COPY deploy/entrypoint.sh /entrypoint.sh
RUN for f in /entrypoint.sh /usr/local/bin/cpu_temp.sh /usr/local/bin/cpu_load.sh /usr/local/bin/mem_usage.sh /etc/snmp/snmpd.conf; do \
        tr -d '\r' < "$f" > "$f.tmp" && mv "$f.tmp" "$f"; \
    done \
    && chmod +x /entrypoint.sh /usr/local/bin/cpu_load.sh /usr/local/bin/cpu_temp.sh /usr/local/bin/mem_usage.sh

EXPOSE 8080

ENTRYPOINT [ "/entrypoint.sh" ]
