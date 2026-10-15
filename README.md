# network-monitor
Convenient Network Monitoring & Management

# Getting Started
Requires [Go](https://go.dev/) 1.27.

```sh
go run cmd/main.go
```

## Dev Host
This runs a simplified static file server for quick iteration web UI development.
> [!NOTE] 
> It does not have access to the API. Only static files within `web/` path.

```sh
go run test/simplehost.go
```

## Run Containerized
Requires [Docker](https://www.docker.com/).

Run composed services:
```sh
docker compose up -d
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

Run unit tests only:
```sh
go test -v ./...
```
- `-v` optionally gives verbose output
