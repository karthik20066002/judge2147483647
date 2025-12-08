#!/bin/bash
# Script Name: install_gvisor.sh
# Description: Automates the installation of gVisor (runsc) and configures
#              the Docker daemon to use it as the default runtime.
# Supports:    Debian/Ubuntu, CentOS, RHEL, Fedora, Alpine, Arch,
#              OpenSUSE, Gentoo, Void.
# Usage:       sudo ./install_gvisor.sh [-y|--yes]

set -euo pipefail

# Constants & Colors
URL_BASE="https://storage.googleapis.com/gvisor/releases/release/latest"
DAEMON_JSON="/etc/docker/daemon.json"

if [ -t 1 ]; then
    RED='\033[0;31m'
    GREEN='\033[0;32m'
    YELLOW='\033[1;33m'
    NC='\033[0m' # No Color
else
    RED='' GREEN='' YELLOW='' NC=''
fi

# Helper Functions
log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_err()  { echo -e "${RED}[ERROR]${NC} $1" >&2; exit 1; }

TMP_DIR=""
cleanup() {
    if [[ -n "$TMP_DIR" && -d "$TMP_DIR" ]]; then
        rm -rf "$TMP_DIR"
    fi
}
trap cleanup EXIT

# 1. Pre-flight Checks 
if [[ "$EUID" -ne 0 ]]; then
    log_err "This script must be run as root (use sudo)."
fi

# Check for WSL
if grep -qi microsoft /proc/version 2>/dev/null; then
    log_warn "WSL environment detected. gVisor may not function correctly under WSL2."
fi

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    log_err "Docker is not installed. Please install Docker before running this script."
fi

# Check if Docker Daemon is actually running
if ! docker info >/dev/null 2>&1; then
    log_err "Docker daemon is not running. Please start Docker and retry."
fi

# Check for sha512sum
if ! command -v sha512sum &> /dev/null; then
    log_err "'sha512sum' command not found. Please install coreutils."
fi

# Check for systemd
if ! pidof systemd >/dev/null && [[ ! -d /run/systemd/system ]]; then
     log_warn "Systemd not detected. Docker restart might require manual intervention."
fi

# Argument Parsing
INTERACTIVE=true
while [[ $# -gt 0 ]]; do
    case "$1" in
        -y|--yes)
            INTERACTIVE=false
            shift
            ;;
        *)
            shift
            ;;
    esac
done

if [[ "$INTERACTIVE" == "true" ]]; then
    echo -e "${YELLOW}=================================================================${NC}"
    echo -e "${YELLOW} ⚠️  CRITICAL OPERATION: gVisor Installation${NC}"
    echo -e "${YELLOW}=================================================================${NC}"
    echo "This script will:"
    echo "  1. Install 'runsc' binaries to /usr/local/bin"
    echo "  2. Modify /etc/docker/daemon.json (merging configurations)"
    echo "  3. RESTART the Docker Daemon (Running containers may stop)"
    echo "================================================================="
    read -p "Proceed? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "Operation aborted by user."
        exit 0
    fi
fi

# 2. Universal Dependency Resolution
install_pkg() {
    local pkg="$1"
    if command -v "$pkg" &> /dev/null; then
        return 0
    fi

    log_info "Dependency '$pkg' missing. Attempting installation..."
    
    # Debian / Ubuntu
    if command -v apt-get &> /dev/null; then
        export DEBIAN_FRONTEND=noninteractive
        apt-get update -qq && apt-get install -y -qq "$pkg"
    
    # RHEL / CentOS / Fedora
    elif command -v dnf &> /dev/null; then
        dnf install -y -q "$pkg"
    elif command -v yum &> /dev/null; then
        yum install -y -q "$pkg"
    
    # Alpine Linux
    elif command -v apk &> /dev/null; then
        apk add -q "$pkg"
    
    # Arch Linux
    elif command -v pacman &> /dev/null; then
        pacman -S --noconfirm --quiet "$pkg"
    
    # OpenSUSE / SLES
    elif command -v zypper &> /dev/null; then
        zypper install -y --no-confirm "$pkg"
    
    # Gentoo
    elif command -v emerge &> /dev/null; then
        emerge -q "$pkg"
    
    # Void Linux
    elif command -v xbps-install &> /dev/null; then
        xbps-install -Sy "$pkg"
    
    else
        log_err "No supported package manager found. Please install '$pkg' manually."
    fi
}

install_pkg "jq"

# 3. Architecture Detection
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64)  ARCH_DIR="x86_64" ;;
    aarch64) ARCH_DIR="arm64" ;;
    *)       log_err "Unsupported architecture: $ARCH" ;;
esac
log_info "Architecture detected: $ARCH ($ARCH_DIR)"

# 4. Download & Verify
download_file() {
    local url="$1"
    local out="$2"
    if command -v wget &> /dev/null; then
        wget -q -O "$out" "$url"
    elif command -v curl &> /dev/null; then
        curl -fsSL -o "$out" "$url"
    else
        install_pkg "wget"
        wget -q -O "$out" "$url"
    fi
}

TMP_DIR="$(mktemp -d)"
pushd "$TMP_DIR" > /dev/null

log_info "Downloading gVisor binaries from Google Storage..."
for file in "runsc" "containerd-shim-runsc-v1"; do
    url="${URL_BASE}/${ARCH_DIR}/${file}"
    
    download_file "$url" "$file" || log_err "Failed to download $file"
    download_file "${url}.sha512" "${file}.sha512" || log_err "Failed to download checksum for $file"
    
    echo "Verifying $file..."
    sha512sum -c "${file}.sha512" > /dev/null || log_err "Checksum mismatch for $file!"
done

# 5. Installation
log_info "Installing binaries to /usr/local/bin..."

mkdir -p /usr/local/bin

chmod 0755 runsc containerd-shim-runsc-v1
mv runsc containerd-shim-runsc-v1 /usr/local/bin/

popd > /dev/null

# 6. Docker Configuration
log_info "Configuring Docker daemon..."

mkdir -p "$(dirname "$DAEMON_JSON")"
[[ -f "$DAEMON_JSON" ]] || echo '{}' > "$DAEMON_JSON"

TMP_JSON="$(mktemp)"

# Merge config using jq
jq '
  .runtimes.runsc.path = "/usr/local/bin/runsc" |
  ."default-runtime" = "runsc"
' "$DAEMON_JSON" > "$TMP_JSON"

if cmp -s "$DAEMON_JSON" "$TMP_JSON"; then
    log_info "Configuration unchanged. Skipping restart."
    rm "$TMP_JSON"
else
    log_warn "Configuration changed. Applying updates..."
    mv "$TMP_JSON" "$DAEMON_JSON"
    
    # Universal Restart Logic
    if command -v systemctl &> /dev/null; then
        systemctl restart docker || log_err "Failed to restart Docker (systemd)."
        log_info "Docker restarted successfully (systemd)."
    elif command -v rc-service &> /dev/null; then
        rc-service docker restart || log_err "Failed to restart Docker (OpenRC)."
        log_info "Docker restarted successfully (OpenRC)."
    elif command -v service &> /dev/null; then
        service docker restart || log_err "Failed to restart Docker (service)."
        log_info "Docker restarted successfully (service)."
    else
        log_warn "Could not detect init system. Please restart Docker manually."
    fi
fi

# 7. Final Verification
log_info "Installation Complete."

# Robust Version Check
if RUNSC_VER=$(/usr/local/bin/runsc --version 2>/dev/null | head -n 1); then
    log_info "Installed: $RUNSC_VER"
else
    log_warn "runsc installed but version check failed (exec error)."
fi

echo "-----------------------------------------------------------------"
echo "Verify functionality with:"
echo "  docker info | grep -i 'Default Runtime'"
echo "-----------------------------------------------------------------"