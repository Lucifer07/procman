#!/bin/bash
# Install ProcMan as a systemd service

set -e

if [ "$EUID" -ne 0 ]; then 
    echo "Please run as root (use sudo)"
    exit 1
fi

INSTALL_DIR="/opt/procman"
SERVICE_FILE="/etc/systemd/system/procman.service"
USER="${SUDO_USER:-$USER}"

echo "Installing ProcMan as systemd service..."

# Create installation directory
mkdir -p "$INSTALL_DIR"

# Copy files
cp procman "$INSTALL_DIR/"
cp -r web "$INSTALL_DIR/"
cp config.example.yaml "$INSTALL_DIR/config.yaml"

# Set ownership
chown -R "$USER:$USER" "$INSTALL_DIR"

# Create systemd service file
cat > "$SERVICE_FILE" << EOF
[Unit]
Description=ProcMan Process Manager
After=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/procman
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd
systemctl daemon-reload

echo "✅ Installation complete!"
echo ""
echo "To start ProcMan:"
echo "  sudo systemctl start procman"
echo ""
echo "To enable on boot:"
echo "  sudo systemctl enable procman"
echo ""
echo "To check status:"
echo "  sudo systemctl status procman"
echo ""
