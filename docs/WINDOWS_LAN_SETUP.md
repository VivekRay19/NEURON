# NEURON Windows LAN Setup Guide

## Overview

This guide covers setting up a NEURON distributed computing cluster across multiple Windows machines on a local area network (LAN). The guide covers coordinator setup, worker enrollment, firewall configuration, and troubleshooting.

## Prerequisites

### Hardware Requirements
- **Minimum**: 2 Windows machines (1 coordinator + 1 worker)
- **Recommended**: 4 Windows machines (1 coordinator + 3 workers)
- All machines on the same trusted Wi-Fi or wired LAN
- Each machine: Windows 10/11, 8GB+ RAM, 4+ CPU cores recommended

### Software Requirements
- **NEURON Desktop Executable**: `neuron-desktop.exe` (built from source)
- **PowerShell**: 5.1+ (built into Windows) or PowerShell 7+
- **Administrator rights**: Required for firewall configuration

### Network Requirements
- All machines on same subnet (e.g., 192.168.1.x)
- Port 50051 (gRPC) and 8080 (HTTP dashboard) accessible
- mDNS/DNS-SD functional (UDP 5353) or manual IP configuration
- Private network profile (not Public)

---

## Quick Start (Automated)

### 1. Build the Desktop Application
```powershell
# On build machine (or any machine with Go + Node.js)
cd D:\Projects\neuron
.\scripts\lan-test.ps1 -WorkerCount 3 -WorkloadType monte_carlo_pi -SampleCount 10000000
```

This script:
1. Builds coordinator, worker, neuronctl binaries
2. Builds React frontend (TypeScript + Vite)
3. Builds Wails desktop application (NSIS installer)
4. Generates auth token, config, and instructions

### 2. Copy Executable to All Machines
Copy `build\bin\neuron-desktop.exe` to each test machine.

### 3. Run Quick Test
On each machine, run:
```powershell
.\lan-test-results\<timestamp>\QUICK_TEST.ps1
```

---

## Manual Setup (Step-by-Step)

### Coordinator Machine (Laptop 1)

#### 1. Generate Auth Token
```powershell
$token = [Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))
$env:neuron_AUTH_TOKEN = $token
# Save token for workers: $token
```

#### 2. Get LAN IP Address
```powershell
ipconfig | Select-String "IPv4"
# Note the IPv4 address (e.g., 192.168.1.10)
```

#### 2. Configure Firewall (Run as Administrator)
```powershell
# gRPC port for worker communication
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" `
  -Direction Inbound -Protocol TCP -LocalPort 50051 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet

# HTTP dashboard (coordinator only)
New-NetFirewallRule -DisplayName "NEURON Coordinator HTTP" `
  -Direction Inbound -Protocol TCP -LocalPort 8080 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

#### 3. Start Coordinator
```powershell
$env:neuron_AUTH_TOKEN = "your-token-here"
.\neuron-desktop.exe
```
Or headless:
```powershell
.\neuron-coordinator.exe --grpc-listen=0.0.0.0:50051 --http-listen=0.0.0.0:8080 `
  --database-path=./data/neuron.db --auth-token=$env:neuron_AUTH_TOKEN
```

#### 4. Access Dashboard
Open browser on coordinator: `http://localhost:8080`

---

### Worker Machines (Laptops 2, 3, 4)

#### 1. Set Auth Token (same as coordinator)
```powershell
$env:neuron_AUTH_TOKEN = "same-token-as-coordinator"
```

#### 2. Start Worker (Auto-discovery via mDNS)
```powershell
.\neuron-worker.exe --auth-token=$env:neuron_AUTH_TOKEN --id=worker-1 --slots=2 --task-type=monte_carlo_pi
```

#### 3. If mDNS Fails (Manual Connection)
```powershell
# Get coordinator LAN IP from step 2 above
.\neuron-worker.exe --coordinator=192.168.1.10:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN --id=worker-1 --slots=2 --task-type=monte_carlo_pi
```

#### 4. Verify in Dashboard
Open `http://<COORDINATOR_IP>:8080` on coordinator machine.
Worker cards should show green "Online" status.

---

## Firewall Configuration Details

### Required Ports

| Port | Protocol | Direction | Purpose |
|------|----------|-----------|---------|
| 50051 | TCP | Inbound (Coordinator) | gRPC worker communication |
| 8080 | TCP | Inbound (Coordinator) | HTTP dashboard (coordinator only) |
| 5353 | UDP | Inbound/Outbound | mDNS/DNS-SD discovery (UDP 5353) |

### Windows Firewall Rules (PowerShell)

```powershell
# Run as Administrator on COORDINATOR machine only

# gRPC port for worker communication
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" `
  -Direction Inbound -Protocol TCP -LocalPort 50051 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet

# HTTP Dashboard (coordinator only - not needed on workers)
New-NetFirewallRule -DisplayName "NEURON Coordinator HTTP" `
  -Direction Inbound -Protocol TCP -LocalPort 8080 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet

# mDNS (if not automatically allowed)
New-NetFirewallRule -DisplayName "NEURON mDNS Discovery" `
  -Direction Inbound -Protocol UDP -LocalPort 5353 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

### Verify Firewall Rules
```powershell
Get-NetFirewallRule -DisplayName "neuron*" | Format-Table DisplayName, Enabled, Direction, Action, LocalPort, Profile
```

---

## mDNS/DNS-SD Discovery

### How It Works
- Coordinator announces via mDNS: `_neuron._tcp.local.` on port 50051
- Workers browse for `_neuron._tcp.local.` services
- TXT record contains: version, grpc_port, cluster info

### Troubleshooting mDNS

#### If Discovery Fails
1. **Check mDNS service**: `Get-Service dnscache` (should be Running)
2. **Check network profile**: Must be "Private", not "Public"
   ```powershell
   Get-NetConnectionProfile
   # If NetworkCategory is Public, change:
   Set-NetConnectionProfile -InterfaceAlias "Ethernet" -NetworkCategory Private
   ```
3. **Check firewall**: UDP 5353 must be allowed
3. **Fallback**: Use `--coordinator=<IP>:50051` flag on worker

#### Manual Connection (Bypass mDNS)
```powershell
# On worker machine
.\neuron-worker.exe --coordinator=192.168.1.10:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN --id=worker-1 --slots=2 --task-type=monte_carlo_pi
```

---

## Worker Enrollment & TLS (M13 Security)

### Secure Mode (Production)
1. **Coordinator**: Start with TLS enabled
   ```powershell
   .\neuron-coordinator.exe --tls-enabled=true --require-mtls=true `
     --tls-cert-file=./certs/coordinator.crt --tls-key-file=./certs/coordinator.key `
     --tls-client-ca-file=./certs/ca.crt --tls-cert-dir=./certs
   ```

2. **Enrollment**: Dashboard â†’ Security â†’ Workers â†’ Create Pairing Code
3. **Worker**: 
   ```powershell
   .\neuron-worker.exe --coordinator=192.168.1.10:50051 `
     --auth-token=$env:neuron_AUTH_TOKEN --id=worker-1 `
     --tls-cert-file=./certs/worker-1.crt --tls-key-file=./certs/worker-1.key `
     --tls-ca-file=./certs/ca.crt
   ```

### Insecure Dev Mode (Testing Only)
```powershell
# Coordinator
.\neuron-coordinator.exe --insecure-dev-mode=true

# Worker
.\neuron-worker.exe --coordinator=192.168.1.10:50051 --insecure-dev-mode=true ...
```
âš ï¸ **Never use in production!** Disables TLS and mTLS.

---

## Testing Checklist

### Pre-Test Validation
- [ ] All machines on same subnet (e.g., 192.168.1.x)
- [ ] Network profile = Private (not Public)
- [ ] Firewall rules applied on coordinator
- [ ] Same auth token on all machines
- [ ] Coordinator IP known to workers (or mDNS working)

### Test Scenarios

#### Basic Cluster (LAN-01 to LAN-03)
1. Start coordinator, verify dashboard at `http://localhost:8080`
2. Start worker(s), verify "Online" in dashboard
3. Submit Monte Carlo Pi job (10M samples)
3. Verify task distribution across workers
4. Verify Pi estimate â‰ˆ 3.14159

#### Worker Disconnect/Reconnect (LAN-04, LAN-05)
1. Submit long-running job (60M samples)
2. Stop worker process (Ctrl+C or Task Manager)
3. Observe: Tasks requeued, lease expires
5. Restart worker
6. Verify: Tasks resume, job completes

#### Coordinator Restart (LAN-06)
1. Submit job, complete some tasks
2. Stop coordinator (Ctrl+C)
3. Restart coordinator
4. Verify: Job state recovered, remaining tasks process

#### Security Tests (LAN-07, LAN-08)
- Invalid token â†’ Connection rejected
- Duplicate worker ID â†’ Rejected

#### Large Workload (LAN-09)
- Monte Carlo Pi: 60M samples, 60 tasks
- Verify distribution across workers

#### Concurrent Workloads (LAN-10)
- Submit Monte Carlo + Mandelbrot + Batch Text Analysis
- Verify all complete correctly

---

## Troubleshooting

### Worker Can't Connect to Coordinator
| Cause | Solution |
|-------|----------|
| Wrong IP/port | Verify coordinator IP, port 50051 |
| Firewall blocking | Check firewall rules, port 50051 |
| Wrong auth token | Must match exactly on all machines |
| Network profile Public | Change to Private: `Set-NetConnectionProfile -NetworkCategory Private` |
| mDNS not working | Use `--coordinator=<IP>:50051` flag |

### Dashboard Not Loading
| Cause | Solution |
|-------|----------|
| HTTP port 8080 blocked | Check firewall rule for port 8080 |
| Wrong address | Use `http://localhost:8080` on coordinator machine |
| TLS enabled but no cert | Use `http://` not `https://` unless TLS configured |

### Worker Shows Offline
| Cause | Solution |
|-------|----------|
| Heartbeat interval too long | Wait 15s (offline threshold) |
| Network interruption | Check connectivity, restart worker |
| Coordinator restarted | Worker should auto-reconnect |

### Tasks Not Distributing
| Cause | Solution |
|-------|----------|
| No available slots | Increase `--slots` on workers |
| Wrong task type | Match `--task-type` to worker capability |
| No tasks in queue | Submit job first via dashboard/API |

---

## Logs and Diagnostics

### Coordinator Logs
```powershell
# Console output shows:
# - Database opened
# - Scheduler started
# - Coordinator server started
# - mDNS announcement started
# - Worker registrations
# - Task leasing/submission
```

### Worker Logs
```powershell
# Console output shows:
# - Connected to coordinator
# - Registered with coordinator
# - Heartbeat sent/received
# - Task leased/executed/completed
# - Reconnection attempts
```

### Enable Debug Logging
```powershell
# Coordinator
$env:neuron_LOG_LEVEL = "debug"
.\neuron-coordinator.exe ...

# Worker
$env:neuron_LOG_LEVEL = "debug"
.\neuron-worker.exe ...
```

---

## Verification Commands

### Check Cluster Status (via API)
```powershell
$headers = @{ Cookie = "neuron_session=<session_id>" }
Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/cluster" -Headers $headers
Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/workers" -Headers $headers
Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/jobs" -Headers $headers
```

### Check Worker Status
```powershell
# On worker machine
Get-Process neuron-worker
# Should show running process

# Check logs for "Successfully registered with coordinator"
```

---

## Quick Reference Card

| Command | Description |
|---------|-------------|
| `.\neuron-desktop.exe` | Start desktop app (coordinator + dashboard) |
| `.\neuron-coordinator.exe --grpc-listen=0.0.0.0:50051` | Headless coordinator |
| `.\neuron-worker.exe --coordinator=IP:50051 --id=w1` | Worker with manual IP |
| `.\neuron-worker.exe --auth-token=TOKEN` | Worker with auto-discovery |
| `$env:neuron_AUTH_TOKEN="..."` | Set shared auth token |
| `New-NetFirewallRule ... -LocalPort 50051` | Open gRPC port |
| `New-NetFirewallRule ... -LocalPort 8080` | Open dashboard port |

---

## Support

- **Documentation**: `docs/` directory
- **Issues**: GitHub Issues at https://github.com/VivekRay19/NEURON
- **Security**: See `docs/security.md` and `docs/THREAT_MODEL.md`
