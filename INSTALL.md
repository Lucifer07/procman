# Installation Guide

## Prerequisites

- Go 1.21 or higher
- Linux/macOS/Windows with bash

## Quick Start

1. Clone or download the project

2. Install dependencies:
```bash
make install
# or
go mod tidy
```

3. Build the project:
```bash
make build
# or
go build -o procman cmd/server/main.go
```

4. Run the server:
```bash
./procman
```

5. Access the dashboard:
- URL: http://localhost:8080
- Username: admin
- Password: admin

## Configuration

### Using config.yaml

Create a `config.yaml` file in the project root:

```yaml
processes:
  - name: my-service
    command: /path/to/your/service
    working_dir: /path/to/workdir
    autorestart: true
    max_restarts: 5
    restart_delay: 5
    env:
      PORT: "8080"
      ENV: production
    group: services
```

The processes will be automatically loaded on startup.

### Using the Web UI

1. Navigate to http://localhost:8080/processes
2. Click "Add Process"
3. Fill in the form
4. Click "Add Process"

## Running as a Service

### systemd (Linux)

Create `/etc/systemd/system/procman.service`:

```ini
[Unit]
Description=ProcMan Process Manager
After=network.target

[Service]
Type=simple
User=youruser
WorkingDirectory=/path/to/procman
ExecStart=/path/to/procman/procman
Restart=always

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable procman
sudo systemctl start procman
```

## Security

Change the default credentials by modifying `cmd/server/main.go`:

```go
r.Use(api.BasicAuth("your-username", "your-password"))
```

## Troubleshooting

### Port already in use
Change the port in `cmd/server/main.go`:
```go
http.ListenAndServe(":8080", r)  // Change 8080 to your port
```

### Database locked
Stop all running instances and delete `procman.db`

### Process won't start
Check logs in the process detail page for error messages
