# Architecture

![Architecture Overview](./assets/ArchitectureOverview.png)

## Project Layout
```sh
cmd/ #Executable code
    main.go # Network Monitor entry point
docs/ # Notes
internal/ # Go modules to be reused throughout the project
    config/ # Module containing settings and configurations to be used while running the program. Handles saving and loading.
    device/ # Module for handling connections with remote devices
    telemetry/ # Module for initializing and handling traces, metrics, and logs
test/ # Integration testing containers and scripts
    simplehost.go # Simple static file server for iterating web UI dev
web/ # Frontend web GUI
    index.html #
```
