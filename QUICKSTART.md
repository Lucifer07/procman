# Quick Start Guide

Get ProcMan up and running in 5 minutes!

## Step 1: Install Dependencies

Make sure you have Go 1.21+ installed:
```bash
go version
```

## Step 2: Build ProcMan

```bash
# Clone or download the project
cd procman

# Install dependencies and clean up
go mod tidy

# Build the binary
go build -o procman cmd/server/main.go
```

Or use the install script:
```bash
chmod +x scripts/install.sh
./scripts/install.sh
```

## Step 3: Run ProcMan

```bash
./procman
```

You should see:
```
🚀 ProcMan starting on http://localhost:8080
📝 Default credentials: admin / admin
```

## Step 4: Access the Dashboard

1. Open your browser to http://localhost:8080
2. Login with:
   - Username: `admin`
   - Password: `admin`

## Step 5: Add Your First Process

### Option A: Using the Web UI

1. Click "Processes" in the sidebar
2. Click "➕ Add Process"
3. Fill in the form:
   - Name: `test-server`
   - Command: `python3 -m http.server 8001`
   - Max Restarts: `3`
   - Check "Auto Restart"
4. Click "Add Process"
5. Click "▶️ Start" to start the process

### Option B: Using a Config File

Create `config.yaml`:
```yaml
processes:
  - name: test-server
    command: python3 -m http.server 8001
    autorestart: true
    max_restarts: 3
    restart_delay: 5
```

Restart ProcMan to load the config.

## Step 6: Monitor Your Process

1. Click on the process name to view details
2. See real-time metrics:
   - CPU usage
   - Memory consumption
   - Uptime
   - Logs

## Common Commands

```bash
# Build
make build

# Run in development mode
make dev

# Run tests
make test

# Clean build artifacts
make clean
```

## Testing with Example Process

Use the included test script:

```bash
# Make it executable
chmod +x examples/test-process.sh

# Add via UI or config:
# Name: test-process
# Command: /path/to/examples/test-process.sh
```

This script will:
- Output logs every 2 seconds
- Generate warnings every 5 iterations
- Exit with error after 20 iterations (to test auto-restart)

## Next Steps

- Read [FEATURES.md](FEATURES.md) for feature comparison
- Check [ARCHITECTURE.md](ARCHITECTURE.md) for technical details
- See [INSTALL.md](INSTALL.md) for production deployment
- Review [examples/sample-processes.yaml](examples/sample-processes.yaml) for more examples

## Troubleshooting

### Port 8080 already in use
Edit `cmd/server/main.go` and change the port:
```go
http.ListenAndServe(":8080", r)  // Change to :8081 or any free port
```

### Process won't start
- Check the command is correct
- Verify the working directory exists
- Check logs in the process detail page
- Ensure the binary/script is executable

### Can't login
Default credentials are `admin` / `admin`. To change them, edit `cmd/server/main.go`:
```go
r.Use(api.BasicAuth("admin", "admin"))  // Change these values
```

### Database locked
Stop all ProcMan instances and delete `procman.db`, then restart.

## Getting Help

- Check existing issues on GitHub
- Read the documentation
- Open a new issue with details

Enjoy using ProcMan! 🚀
