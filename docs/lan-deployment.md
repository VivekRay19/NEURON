# NEURON LAN Deployment Guide

This guide describes how to deploy the NEURON Distributed Computing Platform across multiple Windows laptops connected via a local Wi-Fi network.

## Physical Network Architecture

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                      Wi-Fi Network (LAN)                        â”‚
â”‚                                                                 â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     â”‚
â”‚  â”‚  Laptop 1    â”‚    â”‚  Laptop 2    â”‚    â”‚  Laptop 3    â”‚     â”‚
â”‚  â”‚  Coordinator â”‚â—„â”€â”€â”€â”‚  Worker 1    â”‚    â”‚  Worker 2    â”‚     â”‚
â”‚  â”‚  (Port 50051)â”‚    â”‚  (Slots: 2)  â”‚    â”‚  (Slots: 2)  â”‚     â”‚
â”‚  â”‚  (Port 8080) â”‚    â”‚              â”‚    â”‚              â”‚     â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜     â”‚
â”‚         â”‚                                          â–²            â”‚
â”‚         â”‚                                          â”‚            â”‚
â”‚         â–¼                                          â”‚            â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”                                 â”‚            â”‚
â”‚  â”‚  Laptop 4    â”‚                                 â”‚            â”‚
â”‚  â”‚  Worker 3    â”‚â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜            â”‚
â”‚  â”‚  (Slots: 2)  â”‚                                                â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜                                                â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

- **Coordinator**: Runs on one laptop, listens on `0.0.0.0:50051` (gRPC) and `127.0.0.1:8080` (HTTP/WebSocket)
- **Workers**: Run on other laptops, connect to coordinator's LAN IP address
- **Communication**: gRPC over TCP with shared-token authentication
- **Dashboard**: HTTP API + WebSocket at `http://localhost:8080` (coordinator laptop only)

## Software Requirements

### All Machines
- Windows 10/11 (64-bit)
- Go 1.23+ (only for building from source)
- PowerShell 5.1+ or PowerShell 7+

### Coordinator Machine
- Minimum 2 GB RAM
- Port 50051 (gRPC) and 8080 (HTTP) available

### Worker Machines
- Minimum 1 GB RAM per execution slot
- CPU cores determine maximum concurrent tasks

## Building the Binaries

On a machine with Go installed:

```powershell
cd D:\Projects\neuron
.\scripts\build.ps1
```

This creates three executables in `bin/`:
- `neuron-coordinator.exe` - Coordinator server
- `neuron-worker.exe` - Worker agent
- `neuronctl.exe` - CLI tool (optional)

Copy the `bin/` folder to each target machine, or copy individual executables as needed.

## Coordinator Startup

### 1. Determine Coordinator's LAN IP

On the coordinator machine, run:
```powershell
ipconfig | Select-String "IPv4"
```
Example output: `IPv4 Address. . . . . . . . . . . : 192.168.1.15`

### 2. Configure Authentication Token

Create a shared token (same on all machines):
```powershell
$env:neuron_AUTH_TOKEN = "your-secure-random-token-here"
```
Or create a `config.yaml`:
```yaml
coordinator:
  auth_token: "your-secure-random-token-here"
  grpc_listen: "0.0.0.0:50051"
  http_listen: "0.0.0.0:8080"
  database_path: "./data/neuron.db"
```

### 3. Start Coordinator

```powershell
cd D:\Projects\neuron
$env:neuron_AUTH_TOKEN = "your-secure-random-token-here"
.\bin\neuron-coordinator.exe `
  --grpc-listen=0.0.0.0:50051 `
  --http-listen=127.0.0.1:8080 `
  --database-path=./data/neuron.db `
  --auth-token=$env:neuron_AUTH_TOKEN `
  --lease-duration=20
```

Or use the startup script (auth token required):
```powershell
.\scripts\start-coordinator.ps1 `
  -GrpcListen "0.0.0.0:50051" `
  -HttpListen "127.0.0.1:8080" `
  -AuthToken "your-secure-random-token-here"
```

Expected output:
```
2026-12-08T10:00:00Z INF Database opened successfully path=./data/neuron.db
2026-12-08T10:00:00Z INF Scheduler started
2026-12-08T10:00:00Z INF Coordinator server started
2026-12-08T10:00:00Z INF Starting gRPC server address=0.0.0.0:50051
2026-12-08T10:00:00Z INF Starting HTTP server address=127.0.0.1:8080
```

### 4. Verify Coordinator is Running

```powershell
# Health check (run on coordinator laptop)
Invoke-RestMethod -Uri "http://localhost:8080/api/health"

# Cluster status (run on coordinator laptop)
Invoke-RestMethod -Uri "http://localhost:8080/api/cluster"
```

## Worker Startup

### On Each Worker Machine

```powershell
cd D:\Projects\neuron
$env:neuron_AUTH_TOKEN = "your-secure-random-token-here"
.\bin\neuron-worker.exe `
  --coordinator=192.168.1.15:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN `
  --id=worker-1 `
  --slots=2
```

Or use the startup script:
```powershell
.\scripts\start-worker.ps1 `
  -WorkerId "worker-1" `
  -CoordinatorAddress "192.168.1.15:50051" `
  -AuthToken "your-secure-random-token-here" `
  -MaxConcurrentTasks 2
```

**Important**: 
- `--id` must be unique across all workers
- `--coordinator` uses the coordinator's LAN IP (not localhost)
- `--slots` should not exceed CPU core count

### Verify Worker Registration

On coordinator machine (dashboard runs on localhost):
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/workers"
```

Expected output shows all registered workers with status "ONLINE".

## Windows Firewall Configuration

**Do not disable firewall**. Instead, create inbound rules:

### On Coordinator Machine (Run as Administrator)

```powershell
# gRPC port - allow from local subnet only
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" `
  -Direction Inbound -Protocol TCP -LocalPort 50051 -Action Allow `
  -Profile Private -RemoteAddress LocalSubnet

# HTTP/API port - dashboard runs on localhost, no inbound rule needed
# Do NOT open port 8080 to LAN unless you have implemented dashboard authentication
```

### On Worker Machines

No inbound rules needed (workers initiate outbound connections).

## Connectivity Troubleshooting

### Worker Cannot Connect

1. **Verify coordinator IP**: `ping 192.168.1.15`
2. **Check port accessibility**: `Test-NetConnection -ComputerName 192.168.1.15 -Port 50051`
3. **Check firewall rules**: Ensure inbound rules exist on coordinator
4. **Verify auth token matches**: Both coordinator and worker must use same token
5. **Check coordinator logs**: Look for "Worker registered" messages

### Worker Shows OFFLINE

1. **Check heartbeat interval**: Default 5 seconds, worker goes SUSPECT after 10s, OFFLINE after 15s
2. **Network stability**: Wi-Fi disconnections cause worker to go OFFLINE
3. **Worker process crashed**: Check worker logs for errors

### Dashboard Not Accessible

1. **Verify HTTP port on coordinator laptop**: `Test-NetConnection -ComputerName localhost -Port 8080`
2. **Check CORS**: Dashboard only allows localhost origins
3. **WebSocket**: Uses port 8080 on localhost, path `/ws`

Note: Dashboard is restricted to localhost for security. Access it from the coordinator laptop only.

## Shared-Token Configuration

The authentication token must be identical on all machines:

```powershell
# Option 1: Environment variable (recommended)
$env:neuron_AUTH_TOKEN = "your-secure-random-token-here"

# Option 2: Command line flag
--auth-token=your-secure-random-token-here

# Option 3: Config file (config.yaml)
coordinator:
  auth_token: "your-secure-random-token-here"
worker:
  auth_token: "your-secure-random-token-here"
```

**Security Note**: The default insecure token (`insecure-default-token-change-in-production`) should NEVER be used in production. Generate a secure random token:
```powershell
# Generate secure token
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))
```

## Multi-Worker Testing Procedure

### 1. Start Coordinator
```powershell
# On coordinator laptop (192.168.1.15)
.\scripts\start-coordinator.ps1 -AuthToken "shared-token-123"
```

### 2. Start Workers (one per laptop)
```powershell
# Laptop 2
.\scripts\start-worker.ps1 -WorkerId "worker-1" -CoordinatorAddress "192.168.1.15:50051" -AuthToken "shared-token-123"

# Laptop 3
.\scripts\start-worker.ps1 -WorkerId "worker-2" -CoordinatorAddress "192.168.1.15:50051" -AuthToken "shared-token-123"

# Laptop 4
.\scripts\start-worker.ps1 -WorkerId "worker-3" -CoordinatorAddress "192.168.1.15:50051" -AuthToken "shared-token-123"
```

### 3. Verify Cluster
```powershell
# Run on coordinator laptop
Invoke-RestMethod -Uri "http://localhost:8080/api/cluster"
```
Expected: `online_workers=3`, `total_slots=6`, `available_slots=6`

### 4. Submit Monte Carlo Pi Job
```powershell
# Run on coordinator laptop
$job = Invoke-RestMethod -Uri "http://localhost:8080/api/jobs" -Method POST `
  -ContentType "application/json" `
  -Body '{"job_type": "monte_carlo_pi", "config": {"samples": 30000000}, "task_batch_size": 1000000}'

$jobId = $job.job_id
Write-Host "Submitted job: $jobId"
```

### 5. Monitor Progress
```powershell
# Run on coordinator laptop
# Poll job status
while ($true) {
  $job = Invoke-RestMethod -Uri "http://localhost:8080/api/jobs/$jobId"
  Write-Host "Status: $($job.status), Completed: $($job.completed_tasks)/$($job.total_tasks)"
  if ($job.status -eq "COMPLETED") { break }
  Start-Sleep -Seconds 2
}

# View final result
$job = Invoke-RestMethod -Uri "http://localhost:8080/api/jobs/$jobId"
Write-Host "Pi estimate: $($job.result.pi_estimate)"
Write-Host "Error: $($job.result.pi_error)"
```

### 6. Real-time Dashboard (WebSocket)
Open browser on coordinator laptop to: `http://localhost:8080` (if serving static files) or connect WebSocket client to `ws://localhost:8080/ws`

Note: Dashboard is restricted to localhost. For remote viewing, use SSH tunnel or VPN.

## Fault-Tolerance Testing

### 1. Worker Crash During Computation
```powershell
# On worker laptop, kill the worker process
taskkill /F /IM neuron-worker.exe

# Observe on coordinator: tasks reassigned to other workers
# Job should still complete
```

### 2. Network Disconnect
```powershell
# On worker laptop, disconnect Wi-Fi
# Worker goes SUSPECT -> OFFLINE
# Tasks recovered after lease expiration

# Reconnect Wi-Fi
# Worker auto-reconnects with exponential backoff
# Resumes processing queued tasks
```

### 3. Coordinator Restart
```powershell
# Kill coordinator
taskkill /F /IM neuron-coordinator.exe

# Restart coordinator (same database)
.\scripts\start-coordinator.ps1 -AuthToken "shared-token-123"

# Workers auto-reconnect
# Job history and progress preserved
# Verify on coordinator laptop: Invoke-RestMethod -Uri "http://localhost:8080/api/jobs"
```

## Security Considerations

âš ï¸ **IMPORTANT**: The current gRPC transport is **insecure (plaintext)** and suitable ONLY for:
- Trusted private LAN testing
- Development environments
- Isolated networks

**Do NOT use over untrusted networks** (public Wi-Fi, internet).

For production deployment, implement:
- TLS/mTLS for gRPC
- Token rotation mechanism
- Network segmentation
- Audit logging

## Scaling Recommendations

| Cluster Size | Coordinator Specs | Worker Slots |
|--------------|-------------------|--------------|
| 2-4 workers  | 2 CPU, 4 GB RAM   | 2 per worker |
| 5-10 workers | 4 CPU, 8 GB RAM   | 2-4 per worker |
| 10+ workers  | 8 CPU, 16 GB RAM  | 4-8 per worker |

## Quick Reference

| Component | Default Port | Protocol | Bind Address |
|-----------|-------------|----------|--------------|
| Coordinator gRPC | 50051 | gRPC/TCP | `0.0.0.0:50051` |
| Coordinator HTTP | 8080 | HTTP/WS | `127.0.0.1:8080` |
| Worker â†’ Coordinator | 50051 | gRPC/TCP | (connects to coordinator LAN IP) |

| Flag | Description | Default |
|------|-------------|---------|
| `--grpc-listen` | Coordinator gRPC bind address | `0.0.0.0:50051` |
| `--http-listen` | Coordinator HTTP bind address | `127.0.0.1:8080` |
| `--coordinator` | Worker: coordinator address | `localhost:50051` |
| `--id` | Worker unique ID | `worker-1` |
| `--slots` | Worker concurrent tasks | `2` |
| `--auth-token` | Shared auth token | (from env) |
| `--lease-duration` | Task lease timeout | `20s` |
