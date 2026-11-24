# Architecture

## Production Overview
![Architecture Overview](./assets/ArchitectureOverview.png)

## Testing Overview:
![Testing Overview](./assets/TestingOverview.png)

## Project Layout
```sh
cmd/ #Executable code
    main.go # Network Monitor entry point
deploy/ # Deployment code / scrits
    prometheus/ # Configs for Prometheus metrics deployment
    compose.yml # Docker compose config file
docs/ # Notes
internal/ # Go modules to be reused throughout the project
    analytics/ # Monitoring & Analytics API handlers (devices, alerts) and alert evaluation
    auth/ # Authenication and authroization middleware and handlers
    config/ # Module containing settings and configurations to be used while running the program. Handles saving and loading.
    devices/ # Module for handling connections with remote devices
    telemetry/ # Module for initializing and handling traces, metrics, and logs
    storage/ # Module for storing and querying monitoring data in an embedded SQLite database
        schema.sql # Table definitions (devices, events, alerts, users). Time-series metrics live in Prometheus.
test/ # Integration testing containers and scripts
    compose.yml
    config.yml # Testing service configuration
web/ # Frontend web GUI
    auth.js # Login/out logic
    index.html #
    login.html # Login page if user is unautheticated
Dockerfile # Docker image file
```

## Dependency Tree
Prevent circular dependencies. For example, auth module relies on storage module.
```
analytics <- storage
auth <- storage, config
config
devices <- config
storage
telemetry <- config
```
