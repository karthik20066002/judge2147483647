# gVisor Runtime Setup & Verification Guide

## 1. Installation

Run the installer script on every worker node:

```bash
sudo chmod +x /tmp/install_gvisor.sh
sudo /tmp/install_gvisor.sh
```

The script will:
- download `runsc` and `containerd-shim-runsc-v1`
- verify SHA512 checksums
- install to `/usr/local/bin`
- update `/etc/docker/daemon.json` to set `"default-runtime": "runsc"`

---

## 2. Verify gVisor

### 2.1 Check Docker default runtime

```bash
docker info | grep -i "Default Runtime"
```

Expected output:

```
Default Runtime: runsc
```

### 2.2 Test a container under runsc

```bash
docker run --rm --runtime=runsc alpine uname -a
```

If this runs successfully → gVisor is working.

---

## 3. Troubleshooting

If Docker still uses runc:

```bash
cat /etc/docker/daemon.json
sudo systemctl restart docker
```

Ensure:

```json
{
  "runtimes": {
    "runsc": { "path": "/usr/local/bin/runsc" }
  },
  "default-runtime": "runsc"
}
```

---

## 4. Notes for CEE

- Every worker node must show `Default Runtime: runsc`
- Orchestrator does NOT set runtime explicitly (daemon enforces)
- Runner containers rely on:
  - UID 1001  
  - read-only rootfs  
  - `/tmp` tmpfs mount
