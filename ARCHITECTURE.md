# Architecture Documentation

## Overview

ProcMan is a modern process manager built with clean architecture principles, featuring:
- Separation of concerns
- Dependency injection
- Concurrent process management
- Real-time monitoring

## Project Structure

```
procman/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers.go          # HTTP handlers
│   │   └── middleware.go        # Authentication middleware
│   ├── config/
│   │   └── loader.go            # Configuration loader
│   ├── database/
│   │   └── db.go                # SQLite database layer
│   ├── logger/
│   │   └── logger.go            # File logging system
│   ├── models/
│   │   └── process.go           # Data models
│   ├── monitor/
│   │   └── monitor.go           # Resource monitoring
│   └── process/
│       ├── manager.go           # Process lifecycle management
│       └── manager_test.go      # Unit tests
├── web/
│   ├── templates/
│   │   ├── base.html            # Base layout
│   │   ├── dashboard.html       # Dashboard page
│   │   ├── processes.html       # Process list page
│   │   └── process-detail.html  # Process detail page
│   └── static/                  # Static assets
├── config.example.yaml          # Example configuration
├── Dockerfile                   # Docker build
├── docker-compose.yml           # Docker compose
├── Makefile                     # Build automation
└── README.md                    # Documentation
```

## Core Components

### 1. Process Manager (`internal/process/manager.go`)

Responsible for:
- Starting/stopping processes
- Auto-restart on crash
- Process lifecycle management
- Output capture (stdout/stderr)
- Concurrent process monitoring

Key features:
- Thread-safe with mutex locks
- Goroutine-based monitoring
- Signal handling (SIGTERM, SIGKILL)
- Restart policies

### 2. Monitor (`internal/monitor/monitor.go`)

Tracks:
- CPU usage per process
- Memory consumption
- Process uptime
- System-wide metrics

Uses `gopsutil` library for cross-platform metrics.

### 3. Database Layer (`internal/database/db.go`)

SQLite-based storage for:
- Process configurations
- Process logs
- Persistent state

Schema:
- `processes` table: Process definitions
- `process_logs` table: Log entries with timestamps

### 4. API Handlers (`internal/api/handlers.go`)

REST endpoints:
- `GET /api/processes` - List all processes
- `POST /api/process/start` - Start a process
- `POST /api/process/stop` - Stop a process
- `POST /api/process/restart` - Restart a process
- `POST /api/process` - Create new process
- `DELETE /api/process/{id}` - Delete process
- `GET /api/process/{id}/logs` - Get logs
- `GET /api/system/metrics` - System metrics
- `GET /api/sse/processes` - SSE stream

### 5. Web UI (`web/templates/`)

Built with:
- HTMX for dynamic updates
- TailwindCSS for styling
- Server-Sent Events for real-time data
- Minimal JavaScript

## Data Flow

### Starting a Process

1. User clicks "Start" in UI
2. HTMX sends POST to `/api/process/start`
3. Handler calls `manager.Start(id)`
4. Manager creates `exec.Cmd` with environment
5. Process starts, PID captured
6. Goroutines monitor stdout/stderr
7. Logs written to database
8. Status updated to "running"
9. UI refreshes via HTMX polling

### Monitoring

1. Monitor updates metrics every 2-3 seconds
2. Uses `gopsutil` to read process stats
3. Metrics stored in memory map
4. UI polls `/api/processes` endpoint
5. HTMX updates DOM with new data

### Auto-Restart

1. Process monitor goroutine detects exit
2. Checks if auto-restart enabled
3. Verifies restart count < max_restarts
4. Waits for restart_delay seconds
5. Calls `startProcess()` again
6. Increments restart counter

## Concurrency Model

- Each process has dedicated goroutines:
  - Main monitor (waits for process exit)
  - Stdout reader
  - Stderr reader
- Manager uses `sync.RWMutex` for thread safety
- Stop channel for graceful shutdown
- No shared state between processes

## Security

- Basic authentication on all routes
- Command injection prevention via `exec.Command`
- Input sanitization
- No shell expansion in commands
- Credential validation with constant-time comparison

## Performance Considerations

- Lightweight: Single binary, minimal dependencies
- Efficient: Goroutines for concurrency
- Fast: In-memory metrics cache
- Scalable: Can manage 100+ processes
- Low overhead: ~10-20MB memory footprint

## Extension Points

Easy to add:
- Custom authentication (OAuth, JWT)
- Webhook notifications
- Metrics exporters (Prometheus)
- Additional monitoring (network, disk I/O)
- Process groups management
- Scheduled tasks
- Health checks
