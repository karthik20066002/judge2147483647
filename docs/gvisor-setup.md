# gVisor Runtime Setup & Verification Guide

This guide describes how to install and verify **gVisor (runsc)**, the sandboxing layer used by the Code Execution Engine (CEE) to safely execute untrusted user code.

gVisor provides a userspace kernel that intercepts and emulates syscalls, significantly reducing the attack surface compared to the host kernel.

---

## 1. Automated Installation

The project includes a distribution-aware installer script located at:

```
scripts/install_gvisor.sh
```

The script supports a wide range of Linux distributions (Debian/Ubuntu, CentOS/RHEL/Fedora, Alpine, Arch, OpenSUSE, Gentoo, Void) and performs multiple safety checks before applying any changes.

### Prerequisites

* **Root privileges** (`sudo`)
* **Docker installed and running**
* **Compatible architecture**: `x86_64` or `arm64`
* **Swarm overlay network required by Orchestrator**:

```bash
docker network create --driver overlay --attachable restricted_overlay
```

Without this network, job tasks created by the Orchestrator will fail.

### Installation

Run the installer:

```bash
chmod +x scripts/install_gvisor.sh
sudo ./scripts/install_gvisor.sh
```

To run non-interactively:

```bash
sudo ./scripts/install_gvisor.sh --yes
```

### What the script performs

1. **Environment Detection**
   Detects architecture (`x86_64`, `arm64`), init system (systemd, OpenRC, service), and warns when running under WSL2.

2. **Dependency Resolution**
   Ensures availability of `jq`, `wget` or `curl`, and `sha512sum`.
   Packages are installed using the appropriate package manager for the detected distribution.

3. **Binary Download + Verification**
   Downloads `runsc` and `containerd-shim-runsc-v1` and verifies their integrity using SHA512 checksums from the official Google Storage releases.

4. **Installation**
   Installs binaries into `/usr/local/bin` with correct permissions (`0755`).

5. **Configuration**
   Safely merges the required gVisor runtime configuration into:

   ```
   /etc/docker/daemon.json
   ```

   using `jq`, preserving existing settings.

6. **Daemon Restart**
   Restarts Docker using the detected init system.
   If no init system is detected, the script will warn and require manual restart.

---

## 2. Verification

After installation completes, validate that gVisor is active and functional.

### 2.1 Verify Default Runtime

```bash
docker info | grep -i "Default Runtime"
```

Expected:

```
Default Runtime: runsc
```

### 2.2 Verify Kernel Isolation

```bash
docker run --rm --runtime=runsc alpine uname -a
```

Output should show a gVisor-provided kernel version (e.g., 4.x), distinct from the host kernel.

### 2.3 Verify Access Restriction

gVisor blocks certain privileged syscalls. For example:

```bash
docker run --rm --runtime=runsc alpine dmesg
```

Expected:

```
dmesg: klogctl: Permission denied
```

### 2.4 Verify Installed Version

```bash
/usr/local/bin/runsc --version
```

---

## 3. Troubleshooting

### Installation Failures

* Ensure dependencies (`jq`, `wget`/`curl`, `sha512sum`) are installed.
* Ensure Docker is installed and the daemon is running.
* WSL2 users may experience compatibility limitations; a native Linux environment is recommended.

### Docker Did Not Restart

Manually restart Docker using the appropriate mechanism:

```bash
sudo systemctl restart docker
```

or

```bash
sudo rc-service docker restart
```

or

```bash
sudo service docker restart
```

### Verify daemon.json Content

Ensure it contains:

```json
{
  "runtimes": {
    "runsc": {
      "path": "/usr/local/bin/runsc"
    }
  },
  "default-runtime": "runsc"
}
```

---

## 4. Notes for CEE

* All runner images copy the `/bootstrapper` binary from the shared `cee-base` image.
* All executed tasks rely on gVisor being the system’s **default runtime**.
* Swarm jobs run with:

  * Non-root user (`uid 1001`)
  * Read-only root filesystem
  * Writable `tmpfs` mounted at `/tmp`
  * Network isolation through `restricted_overlay`
