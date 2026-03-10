#!/bin/bash
set -euo pipefail

# SkillDeploy Agent Installer
# Usage: curl -fsSL https://app.skilldeploy.com/install.sh | bash -s -- --token YOUR_TOKEN --server wss://app.skilldeploy.com/ws/agent

AGENT_VERSION="0.1.0"
INSTALL_DIR="/usr/local/bin"
SERVICE_NAME="skilldeploy-agent"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log()  { echo -e "${GREEN}[SkillDeploy]${NC} $1"; }
warn() { echo -e "${YELLOW}[SkillDeploy]${NC} $1"; }
err()  { echo -e "${RED}[SkillDeploy]${NC} $1" >&2; }

# Parse arguments
TOKEN=""
SERVER=""

while [[ $# -gt 0 ]]; do
  case $1 in
    --token)  TOKEN="$2"; shift 2 ;;
    --server) SERVER="$2"; shift 2 ;;
    *) err "Unknown option: $1"; exit 1 ;;
  esac
done

if [ -z "$TOKEN" ] || [ -z "$SERVER" ]; then
  err "Usage: install.sh --token YOUR_TOKEN --server SERVER_URL"
  exit 1
fi

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case $ARCH in
  x86_64)  ARCH="amd64" ;;
  aarch64) ARCH="arm64" ;;
  arm64)   ARCH="arm64" ;;
  *)       err "Unsupported architecture: $ARCH"; exit 1 ;;
esac

log "Installing SkillDeploy Agent v${AGENT_VERSION} (${OS}/${ARCH})..."

# Download agent binary
DOWNLOAD_URL="https://github.com/skilldeploy/agent/releases/download/v${AGENT_VERSION}/skilldeploy-agent-${OS}-${ARCH}"
log "Downloading from ${DOWNLOAD_URL}..."
# TODO: Implement actual download
# curl -fsSL "$DOWNLOAD_URL" -o "${INSTALL_DIR}/${SERVICE_NAME}"
# chmod +x "${INSTALL_DIR}/${SERVICE_NAME}"

# Create systemd service (Linux)
if [ "$OS" = "linux" ] && command -v systemctl &> /dev/null; then
  log "Creating systemd service..."
  cat > /etc/systemd/system/${SERVICE_NAME}.service << EOF
[Unit]
Description=SkillDeploy Agent
After=network.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/${SERVICE_NAME} --server ${SERVER} --token ${TOKEN}
Restart=always
RestartSec=10
Environment=SKILLDEPLOY_SERVER=${SERVER}
Environment=SKILLDEPLOY_TOKEN=${TOKEN}

[Install]
WantedBy=multi-user.target
EOF

  systemctl daemon-reload
  systemctl enable ${SERVICE_NAME}
  systemctl start ${SERVICE_NAME}
  log "Agent service started!"
else
  warn "systemd not available. Run the agent manually:"
  warn "  ${INSTALL_DIR}/${SERVICE_NAME} --server ${SERVER} --token ${TOKEN}"
fi

log "Installation complete!"
