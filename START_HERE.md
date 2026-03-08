# 🚀 Start Here - ProcMan Quick Setup

Welcome to ProcMan! This guide will get you up and running in under 5 minutes.

## Prerequisites

- Go 1.21 or higher installed
- Linux, macOS, or Windows with bash

Check your Go version:
```bash
go version
```

## Step-by-Step Setup

### 1️⃣ Install Dependencies

```bash
go mod tidy
```

This will add missing dependencies and clean up go.mod.

### 2️⃣ Build ProcMan

```bash
make build
```

Or manually:
```bash
go build -o procman cmd/server/main.go
```

You should now have a `procman` binary in your directory.

### 3️⃣ Start ProcMan

```bash
./procman
```

You should see:
```
🚀 ProcMan starting on http://localhost:8080
📝 Default credentials: admin / admin
```

### 4️⃣ Open the Dashboard

1. Open your browser
2. Go to: http://localhost:8080
3. Login with:
   - Username: `admin`
   - Password: `admin`

🎉 You're in! You should see the dashboard with system metrics.

## Your First Process

Let's add a simple test process:

### Option A: Using the Web UI (Recommended)

1. Click **"Processes"** in the sidebar
2. Click **"➕ Add Process"** button
3. Fill in:
   - **Name**: `test-server`
   - **Command**: `python3 -m http.server 8001`
   - **Max Restarts**: `3`
   - ✅ Check **"Auto Restart"**
4. Click **"Add Process"**
5. Click **"▶️ Start"** to start it
6. Visit http://localhost:8001 to see it running!

### Option B: Using a Config File

1. Create `config.yaml`:
```yaml
processes:
  - name: test-server
    command: python3 -m http.server 8001
    autorestart: true
    max_restarts: 3
```

2. Restart ProcMan:
```bash
# Stop with Ctrl+C, then:
./procman
```

3. The process will be loaded automatically
4. Start it from the web UI

## Explore Features

### View Process Details
- Click on any process name
- See CPU usage, memory, uptime
- View live logs
- Control the process

### Monitor System
- Dashboard shows overall CPU and memory
- Real-time updates every 2-3 seconds
- Process count and status

### Manage Processes
- **▶️ Start** - Start a stopped process
- **⏹️ Stop** - Stop a running process
- **🔄 Restart** - Restart a process
- **🗑️ Delete** - Remove a process

## Test Auto-Restart

Want to see auto-restart in action?

1. Use the included test script:
```bash
chmod +x examples/test-process.sh
```

2. Add it via the UI:
   - **Name**: `crash-test`
   - **Command**: `/full/path/to/examples/test-process.sh`
   - ✅ **Auto Restart**: enabled
   - **Max Restarts**: `5`

3. Start it and watch the logs
4. It will crash after 20 iterations
5. ProcMan will automatically restart it!

## Common Commands

```bash
# Build
make build

# Run
./procman

# Run tests
make test

# Clean up
make clean

# Run in development mode
make dev
```

## API Quick Test

Test the API with curl:

```bash
# Get all processes
curl -u admin:admin http://localhost:8080/api/processes

# Get system metrics
curl -u admin:admin http://localhost:8080/api/system/metrics

# Create a process
curl -u admin:admin -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-process",
    "command": "sleep 30",
    "autorestart": true,
    "max_restarts": 3
  }'
```

## What's Next?

### Learn More
- 📖 [QUICKSTART.md](QUICKSTART.md) - Detailed quick start
- 🏗️ [ARCHITECTURE.md](ARCHITECTURE.md) - How it works
- ⚡ [FEATURES.md](FEATURES.md) - Feature comparison
- 🧪 [TESTING.md](TESTING.md) - Testing guide

### Production Deployment
- 🐳 [Docker Setup](docker-compose.yml) - Container deployment
- 🔧 [Systemd Service](scripts/systemd-install.sh) - System service
- 📋 [Install Guide](INSTALL.md) - Production installation

### Examples
- 📝 [Sample Configs](examples/sample-processes.yaml) - More examples
- 🧪 [Test Process](examples/test-process.sh) - Test script

## Troubleshooting

### Port 8080 in use?
Edit `cmd/server/main.go` line 67:
```go
http.ListenAndServe(":8080", r)  // Change to :8081
```

### Process won't start?
- Check the command is correct
- Verify working directory exists
- Check logs in process detail page
- Ensure executable permissions

### Can't login?
Default is `admin` / `admin`. To change, edit `cmd/server/main.go` line 52:
```go
r.Use(api.BasicAuth("admin", "admin"))  // Change these
```

### Need help?
- Check [TESTING.md](TESTING.md) for common issues
- Review [INSTALL.md](INSTALL.md) for setup problems
- Read [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for overview

## Quick Reference

### File Locations
- **Binary**: `./procman`
- **Database**: `./procman.db`
- **Config**: `./config.yaml` (optional)
- **Logs**: Stored in database

### Default Settings
- **Port**: 8080
- **Username**: admin
- **Password**: admin
- **Database**: procman.db

### Key Directories
- `cmd/` - Main application
- `internal/` - Core logic
- `web/` - UI templates
- `examples/` - Sample configs
- `scripts/` - Helper scripts

## Success Checklist

- ✅ Go 1.21+ installed
- ✅ Dependencies downloaded
- ✅ ProcMan built successfully
- ✅ Server running on port 8080
- ✅ Dashboard accessible in browser
- ✅ Can login with admin/admin
- ✅ Added and started a test process
- ✅ Viewing process metrics and logs

If you've checked all these, you're ready to use ProcMan! 🎉

## Need More Help?

1. Read the documentation files (*.md)
2. Check the examples directory
3. Review the code comments
4. Run the test suite: `./scripts/test-suite.sh`

---

**Happy Process Managing!** 🚀

For detailed documentation, start with [README.md](README.md)
