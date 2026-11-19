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

RUN apk add ca-certificates # For TLS

WORKDIR /root

COPY --from=builder /network-monitor .
# Ensure web assets are available to server
# TODO: check source and destination
COPY --from=builder /app/web ./web

EXPOSE 8080

ENTRYPOINT [ "./network-monitor" ]
