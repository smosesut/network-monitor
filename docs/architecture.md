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
    prometheus/ # Configs for Prometheus metrics deployment; rules.yml holds the alert rules
    compose.yml # Docker compose config file
    config.default.yml # Sample/default configuration
docs/ # Notes
internal/ # Go modules to be reused throughout the project
    alerts/ # Receives alerts pushed by Prometheus (rules in deploy/prometheus/rules.yml) and serves /api/alerts + ack
    auth/ # Authenication and authroization middleware and handlers
    config/ # Module containing settings and configurations to be used while running the program. Handles saving and loading.
    devices/ # Remote device connections (SNMP/SSH) and the /api/devices handler
    telemetry/ # Module for initializing and handling traces, metrics, and logs
    storage/ # Module for storing and querying monitoring data in an embedded SQLite database
        schema.sql # Table definitions (devices, events, alerts, users). Time-series metrics live in Prometheus.
test/ # Integration testing containers and scripts
    k6/ # Testing scripts to run
    web-service/ # Example server to observe during testing
    compose.yml
    config.yml # Testing service configuration
web/ # Frontend web GUI
    api.js # Logic to fetch data from our service
    auth.js # Login/out logic
    dashboard.js # Logic to render dashboard elements
    index.html # Main page
    login.html # Login page if user is unautheticated
    style.css # Global styling
Dockerfile # Docker image file
```

## Dependency Tree
Prevent circular dependencies. For example, auth module relies on storage module.
```
auth <- storage, config
config
devices <- config, storage
alerts <- storage
storage
telemetry <- config
```
