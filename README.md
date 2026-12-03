# network-monitor
Convenient Network Monitoring & Management

# Getting Started
Requires [Go](https://go.dev/) 1.27.
```sh
go run cmd/main.go -config <path_to_config.yml>
```
- `-config` path to the configuration file 
- `-dev` optionally reduces the security requirements for testing

## Run Containerized
Requires [Docker](https://www.docker.com/).

Clean build:
```sh
docker compose -f deploy/compose.yml build --no-cache
```

Run composed services:
```sh
docker compose -f deploy/compose.yml up -d
```
- `-d` runs the container in detached mode 

Build container image only:
```sh
docker build -t network-monitor-img .
```

Run container image only:
```sh
docker run --rm --name network-monitor network-monitor-img
```
- `--rm` removes the container after use
- Optional `-d` runs the container in detached mode

## Testing

Run stress tests:
```sh
docker compose -f test/compose.yml build --no-cache && \
docker compose -f test/compose.yml up -d
```

Run unit tests only:
```sh
go test -v ./...
```
- `-v` optionally gives verbose output
