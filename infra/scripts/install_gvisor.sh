#!/bin/bash
# Installs gVisor (runsc + containerd shim), validates checksums,
# and configures Docker to use runsc as the default runtime.
set -euo pipefail

log() {
    echo "[$(date +'%Y-%m-%dT%H:%M:%S%z')] $@"
}

error() {
    echo "[ERROR] $@" >&2
    exit 1
}

# Ensure script is run as root (required for /usr/local/bin + Docker config)
if [[ "$EUID" -ne 0 ]]; then
  error "This script must be run as root (use sudo)."
fi

URL_BASE="https://storage.googleapis.com/gvisor/releases/release/latest"

# Architecture Detection
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)
    ARCH_DIR="x86_64"
    ;;
  aarch64)
    ARCH_DIR="arm64"
    ;;
  *)
    error "Unsupported architecture: $ARCH"
    ;;
esac
log "Detected architecture: $ARCH ($ARCH_DIR)"

# Ensure wget or curl is available
if ! command -v wget &> /dev/null && ! command -v curl &> /dev/null; then
  log "wget/curl not found — installing wget..."
  apt-get update && apt-get install -y wget
fi

# Helper: download using wget or curl
download_file() {
  local url="$1"
  local out="$2"
  if command -v wget &> /dev/null; then
    wget -q -O "$out" "$url"
  else
    curl -fsSL -o "$out" "$url"
  fi
}

# Download + SHA512 Verification
download_and_verify() {
    local binary="$1"
    local url="${URL_BASE}/${ARCH_DIR}/${binary}"

    log "Downloading $binary..."
    download_file "$url" "$binary" || error "Failed to download $binary"

    log "Downloading checksum..."
    download_file "${url}.sha512" "${binary}.sha512" || error "Failed to download checksum"

    log "Validating checksum..."
    sha512sum -c "${binary}.sha512" || error "Checksum mismatch for $binary"
    rm "${binary}.sha512"
}

# Temporary working directory
mount_dir="$(mktemp -d /tmp/gvisor_install.XXXXXX)"
pushd "$mount_dir" > /dev/null

download_and_verify "runsc"
download_and_verify "containerd-shim-runsc-v1"


# Install binaries
log "Installing binaries to /usr/local/bin..."
install -m 0755 runsc /usr/local/bin/runsc
install -m 0755 containerd-shim-runsc-v1 /usr/local/bin/containerd-shim-runsc-v1

popd > /dev/null
rm -rf "$mount_dir"

# Configure Docker daemon.json
log "Configuring Docker daemon runtime = runsc..."

# Ensure jq exists
if ! command -v jq &> /dev/null; then
    log "jq not found — installing..."
    apt-get update && apt-get install -y jq
fi

DAEMON_JSON="/etc/docker/daemon.json"
mkdir -p "$(dirname "$DAEMON_JSON")"

# Create daemon.json if missing
[[ -f "$DAEMON_JSON" ]] || echo '{}' > "$DAEMON_JSON"

TMP_JSON="$(mktemp)"

# Merge runsc runtime + default-runtime setting
jq '
  .runtimes.runsc.path = "/usr/local/bin/runsc" |
  ."default-runtime" = "runsc"
' "$DAEMON_JSON" > "$TMP_JSON"

# Only restart Docker if config changed (idempotent)
if cmp -s "$DAEMON_JSON" "$TMP_JSON"; then
    log "No changes detected — skipping Docker restart."
    rm "$TMP_JSON"
else
    log "Updating daemon.json and restarting Docker..."
    mv "$TMP_JSON" "$DAEMON_JSON"
    systemctl restart docker
    log "Docker restarted successfully."
fi

log "gVisor installation COMPLETE."
log "Verify with: docker info | grep -i 'Default Runtime'"
