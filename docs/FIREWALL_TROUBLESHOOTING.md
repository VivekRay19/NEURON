# NEURON Firewall & Network Troubleshooting Guide

## Overview

This guide helps diagnose and resolve network connectivity issues in NEURON distributed computing clusters on Windows LAN environments.

## Required Ports

| Port | Protocol | Direction | Machine | Purpose |
|------|----------|-----------|---------|---------|
| 50051 | TCP | Inbound | Coordinator | gRPC worker communication |
| 8080 | TCP | Inbound | Coordinator | HTTP dashboard |
| 5353 | UDP | Inbound/Outbound | Both | mDNS/DNS-SD discovery |
| 50051 | TCP | Outbound | Worker | gRPC to coordinator |

---

## Common Issues & Solutions

### 1. Worker Cannot Connect to Coordinator

#### Symptom
Worker logs show connection errors or timeout when connecting to coordinator.

#### Diagnosis Steps

1. **Verify coordinator is running and listening**
   ```powershell
   # On coordinator machine
   netstat -an | FindStr :50051
   # Should show: TCP  0.0.0.0:50051  0.0.0.0:0  LISTENING
   ```

2. **Test connectivity from worker machine**
   ```powershell
   # Test TCP connectivity
   Test-NetConnection -ComputerName <COORDINATOR_IP> -Port 50051
   # Should show: TcpTestSucceeded : True
   ```

3. **Check firewall on coordinator**
   ```powershell
   # Check if rule exists
   Get-NetFirewallRule -DisplayName "neuron*"
   
   # Check if rule is enabled
   Get-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" | Select-Object Enabled, Direction, Action, LocalPort
   ```

#### Common Causes & Fixes

| Cause | Solution |
|-------|----------|
| Firewall blocking port 50051 | Add inbound rule: `New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" -Direction Inbound -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private -RemoteAddress LocalSubnet` |
| Network profile is "Public" | Change to Private: `Set-NetConnectionProfile -InterfaceAlias "Ethernet" -NetworkCategory Private` |
| Wrong IP address | Verify coordinator LAN IP with `ipconfig` |
| Coordinator not listening on 0.0.0.0 | Use `--grpc-listen=0.0.0.0:50051` |
| Multiple network adapters | Bind to specific interface or use `0.0.0.0` |

---

### 2. Dashboard Not Accessible

#### Symptom
Cannot access `http://localhost:8080` or `http://<coordinator_ip>:8080`

#### Diagnosis
```powershell
# Check if HTTP server is listening
netstat -an | FindStr :8080

# Test locally
Invoke-WebRequest http://localhost:8080 -UseBasicParsing
```

#### Common Causes
| Cause | Solution |
|-------|----------|
| HTTP server bound to 127.0.0.1 only | Use `--http-listen=0.0.0.0:8080` for LAN access |
| Firewall blocking port 8080 | Add firewall rule for port 8080 |
| HTTP server not started | Check coordinator logs for HTTP server startup |

#### Fix
```powershell
# Add firewall rule for dashboard
New-NetFirewallRule -DisplayName "NEURON Coordinator HTTP" `
  -Direction Inbound -Protocol TCP -LocalPort 8080 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

---

### 3. mDNS/DNS-SD Discovery Not Working

#### Symptoms
- Workers cannot discover coordinator automatically
- Dashboard shows "No coordinators discovered"

#### Diagnosis
```powershell
# Check if mDNS service is running
Get-Service dnscache

# Check network profile (must be Private)
Get-NetConnectionProfile

# Test mDNS resolution
Resolve-DnsName -Name "neuron-coordinator.local" -Type PTR
```

#### Common Causes & Fixes

| Issue | Solution |
|-------|----------|
| Network profile is "Public" | `Set-NetConnectionProfile -InterfaceAlias "Ethernet" -NetworkCategory Private` |
| Windows Firewall blocking mDNS (UDP 5353) | Allow UDP 5353 inbound/outbound on Private profile |
| Network interface not supporting multicast | Use manual `--coordinator=<IP>:50051` flag |
| Multiple network interfaces | Use `SetPreferredInterfaces()` in discovery config |
| Antivirus blocking mDNS | Add exception for `zeroconf`/`mDNS` traffic |

#### Manual Connection Fallback
```powershell
# Always works if network connectivity exists
.\neuron-worker.exe --coordinator=192.168.1.10:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN --id=worker-1 --slots=2
```

---

### 3. Dashboard Shows Worker as Offline

#### Symptoms
Worker shows "Offline" or "Suspect" in dashboard despite running.

#### Causes & Solutions

| Cause | Solution |
|-------|----------|
| Heartbeat interval too aggressive | Increase `--heartbeat-interval` (default 5s) |
| Network latency/spikes | Increase `--worker-suspect-threshold` (default 10s) |
| Worker process crashed | Check worker logs, restart worker |
| Coordinator can't reach worker | Check bidirectional connectivity |
| Lease expired | Worker heartbeat not received within lease duration |

#### Configuration Tuning
```powershell
# More tolerant settings for unstable networks
.\neuron-coordinator.exe --heartbeat-interval=10 `
  --worker-suspect-threshold=30 --worker-offline-threshold=45
```

---

### 4. Authentication Failures

#### Symptoms
- "Invalid authentication token" errors
- Worker registration rejected
- Dashboard login fails

#### Checks
```powershell
# Verify token matches exactly (case-sensitive, no extra spaces)
$env:neuron_AUTH_TOKEN
# Compare on coordinator and worker machines

# Check for special characters that need escaping
$env:neuron_AUTH_TOKEN | ForEach-Object { $_ -replace '[''"]', '' }
```

#### Token Requirements
- Must be identical on all machines (case-sensitive)
- Base64-encoded 32-byte random value recommended
- No whitespace, newlines, or special shell characters

---

### 5. Worker Registration Failures

#### Symptoms
- "Registration rejected" message
- Worker doesn't appear in dashboard

#### Common Causes
| Cause | Solution |
|-------|----------|
| Duplicate worker ID | Use unique `--id` per worker |
| Auth token mismatch | Ensure identical token on all machines |
| Coordinator at capacity | Increase worker slot limits |
| TLS/cert mismatch | Verify certs match CA, check expiry |

---

### 6. Task Execution Failures

#### Symptoms
- Tasks stay in QUEUED state
- Tasks fail with errors
- Results not aggregating

#### Diagnosis
```powershell
# Check task queue status
Invoke-RestMethod -Uri "http://localhost:8080/api/jobs" -Headers $headers

# Check worker status
Invoke-RestMethod -Uri "http://localhost:8080/api/workers" -Headers $headers
```

#### Common Issues
| Issue | Solution |
|-------|----------|
| No available slots | Increase `--slots` on workers |
| Unsupported task type | Match `--task-type` to worker capability |
| Worker offline | Check worker connectivity, restart |
| Resource limits exceeded | Reduce task batch size, check limits |

---

### 7. Coordinator Restart Issues

#### Symptoms
- Job state lost after restart
- Tasks not recovered
- Database errors on startup

#### Checks
```powershell
# Verify database integrity
.\neuronctl db verify --db-path ./data/neuron.db

# Check database locks
# Ensure only ONE coordinator instance runs
```

#### Recovery
- Ensure single coordinator instance (lock file prevents duplicates)
- Database auto-recovers on startup (WAL mode)
- Lease recovery automatic on startup

---

### 8. Performance Issues

#### Slow Task Distribution
- Check worker count vs task count
- Verify fair-share scheduling working
- Check network latency between machines

#### High Memory Usage
- Monitor checkpoint sizes (max 1MB)
- Reduce task batch size
- Enable checkpoint compression

#### High CPU on Coordinator
- Reduce heartbeat frequency
- Disable debug logging
- Check for runaway goroutines: `go tool pprof`

---

## Diagnostic Commands Reference

### Network Diagnostics
```powershell
# Test coordinator connectivity
Test-NetConnection -ComputerName <COORD_IP> -Port 50051

# Check listening ports
netstat -an | FindStr :50051
netstat -an | FindStr :8080

# Check firewall rules
Get-NetFirewallRule -DisplayName "neuron*" | Format-Table DisplayName, Enabled, Direction, Action, LocalPort

# Check network profile
Get-NetConnectionProfile

# Test mDNS
Resolve-DnsName -Name "neuron-coordinator.local" -Type PTR
```

### Service Diagnostics
```powershell
# Check if processes running
Get-Process neuron*

# Check logs (if file logging enabled)
Get-Content neuron.log -Tail 50

# Check database
.\neuronctl db verify --db-path ./data/neuron.db
```

### Resource Monitoring
```powershell
# CPU/Memory
Get-Process neuron* | Select-Object Id, ProcessName, CPU, WorkingSet, PM

# Network connections
Get-NetTCPConnection -OwningProcess (Get-Process neuron-coordinator).Id
```

---

## Quick Reference: Firewall Commands

### Coordinator Machine (Run as Admin)
```powershell
# gRPC port
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" -Direction Inbound -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private -RemoteAddress LocalSubnet

# HTTP Dashboard
New-NetFirewallRule -DisplayName "NEURON Coordinator HTTP" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow -Profile Private -RemoteAddress LocalSubnet

# mDNS (if needed)
New-NetFirewallRule -DisplayName "NEURON mDNS" -Direction Inbound -Protocol UDP -LocalPort 5353 -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

### Worker Machine (Usually Not Needed)
```powershell
# Only if worker needs to accept incoming connections (rare)
# Workers typically only make OUTBOUND connections
```

---

## Verification Checklist

After applying firewall rules:
- [ ] `Test-NetConnection -ComputerName <COORD_IP> -Port 50051` â†’ TcpTestSucceeded: True
- [ ] `Test-NetConnection -ComputerName <COORD_IP> -Port 8080` â†’ TcpTestSucceeded: True (coordinator only)
- [ ] Dashboard loads at `http://<COORD_IP>:8080`
- [ ] Worker registers and shows "Online" in dashboard
- [ ] Job submission works and tasks distribute
- [ ] Results aggregate correctly

---

## Still Having Issues?

1. **Enable debug logging**:
   ```powershell
   $env:neuron_LOG_LEVEL = "debug"
   .\neuron-coordinator.exe ...
   ```

2. **Check both coordinator AND worker logs** for error messages

3. **Verify both machines on same subnet** (`ipconfig` on both)

4. **Try manual connection** to bypass mDNS:
   ```powershell
   .\neuron-worker.exe --coordinator=<COORD_IP>:50051 --auth-token=...
   ```

5. **Temporarily disable firewall** (test only!):
   ```powershell
   Set-NetFirewallProfile -Profile Private -Enabled False
   # Test, then re-enable:
   Set-NetFirewallProfile -Profile Private -Enabled True
   ```

---

## Getting Help

If issues persist:
1. Collect: Coordinator logs, Worker logs, Firewall rules, Network config
2. Run: `.\scripts\lan-test.ps1` (automated diagnostics)
3. File issue at: https://github.com/VivekRay19/NEURON/issues
4. Include: OS version, Go version, NEURON version, network topology
