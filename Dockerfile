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

EXPOSE 8080

CMD [ "./network-monitor" ]
