# ProcMan - Modern Process Manager

A lightweight, modern process manager built with Go, HTMX, and TailwindCSS. Think Supervisord, but with a modern UI, better monitoring, and real-time updates.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)

## ✨ Features

- 🚀 **Process Management** - Start, stop, restart processes with ease
- 📊 **Real-time Monitoring** - CPU, memory, uptime tracking per process
- 🔄 **Auto-restart** - Configurable restart policies on crash
- 📝 **Log Management** - Structured logs with web-based viewer
- 🎨 **Modern UI** - Built with HTMX and TailwindCSS
- ⚡ **Lightweight** - Single binary, ~15-20MB memory footprint
- 🔐 **Secure** - Basic authentication with configurable credentials
- 🐳 **Docker Ready** - Includes Dockerfile and docker-compose
- 📡 **REST API** - Full API for automation and integration
- 🔴 **Live Updates** - Server-Sent Events for real-time dashboard

## 🚀 Quick Start

```bash
# Build
go build -o procman cmd/server/main.go

# Run
./procman

# Access dashboard at http://localhost:8080
# Default credentials: admin / admin
```

See [QUICKSTART.md](QUICKSTART.md) for detailed instructions.

## 📦 Installation

### From Source

```bash
git clone <repository-url>
cd procman
make install  # runs go mod tidy
make build
./procman
```

### Using Docker

```bash
docker-compose up -d
```

### As System Service

```bash
sudo ./scripts/systemd-install.sh
sudo systemctl start procman
```

See [INSTALL.md](INSTALL.md) for more installation options.

## 📖 Documentation

- [Quick Start Guide](QUICKSTART.md) - Get started in 5 minutes
- [Installation Guide](INSTALL.md) - Detailed installation instructions
- [Architecture](ARCHITECTURE.md) - Technical architecture and design
- [Features Comparison](FEATURES.md) - ProcMan vs Supervisord
- [Contributing](CONTRIBUTING.md) - How to contribute

## 🎯 Use Cases

- **Development** - Run multiple microservices locally
- **Production** - Lightweight alternative to systemd
- **CI/CD** - Manage test services and build processes
- **Containers** - Single binary process manager for Docker

## 📋 Configuration

### YAML Configuration

```yaml
processes:
  - name: api-service
    command: ./api
    working_dir: /app
    autorestart: true
    max_restarts: 5
    restart_delay: 5
    env:
      PORT: "8080"
      ENV: production
    group: services
```

### Web UI

Add processes directly through the modern web interface - no config files needed!

## 🔌 API Endpoints

```
GET    /api/processes           - List all processes
POST   /api/process/start       - Start a process
POST   /api/process/stop        - Stop a process
POST   /api/process/restart     - Restart a process
POST   /api/process             - Create new process
DELETE /api/process/{id}        - Delete process
GET    /api/process/{id}/logs   - Get process logs
GET    /api/system/metrics      - System metrics
GET    /api/sse/processes       - SSE stream
```

## 🏗️ Project Structure

```
procman/
├── cmd/server/          # Application entry point
├── internal/
│   ├── api/            # HTTP handlers and middleware
│   ├── config/         # Configuration loader
│   ├── database/       # SQLite database layer
│   ├── logger/         # Logging system
│   ├── models/         # Data models
│   ├── monitor/        # Resource monitoring
│   └── process/        # Process management
├── web/
│   ├── templates/      # HTMX templates
│   └── static/         # Static assets
├── examples/           # Example configurations
└── scripts/            # Installation scripts
```

## 🎨 Screenshots

### Dashboard
Modern overview with real-time system metrics and process status.

### Process Management
Start, stop, restart processes with a single click. View detailed metrics and logs.

### Process Details
Deep dive into individual processes with CPU, memory, uptime, and live log streaming.

## 🔧 Tech Stack

- **Backend**: Go 1.21+
- **Web Framework**: chi router
- **Frontend**: HTMX + TailwindCSS
- **Database**: SQLite
- **Monitoring**: gopsutil
- **Real-time**: Server-Sent Events (SSE)

## 🤝 Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by Supervisord
- Built with modern Go practices
- UI powered by HTMX and TailwindCSS

## 🔗 Links

- [Report Bug](https://github.com/yourusername/procman/issues)
- [Request Feature](https://github.com/yourusername/procman/issues)
- [Documentation](https://github.com/yourusername/procman/wiki)

---

Made with ❤️ by the ProcMan team
