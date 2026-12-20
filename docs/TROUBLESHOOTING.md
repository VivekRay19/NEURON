# NEURON Troubleshooting Guide

## Quick Diagnosis

| Symptom | Likely Cause | Quick Check |
|---------|--------------|-------------|
| Coordinator won't start | Port in use, bad config | `netstat -an \| findstr 50051` |
| Worker can't connect | Network, TLS, auth | `Test-NetConnection -ComputerName <coord> -Port 50051` |
| Tasks not executing | No workers, wrong task type | `curl http://coord:8080/api/workers` |
| Dashboard shows no data | WebSocket disconnected, auth | Check browser console, auth cookie |
| Jobs stuck QUEUED | No eligible workers | Check worker slots, task types |
| Checkpoint errors | Size limit, sequence mismatch | Check logs for "checkpoint" |

---

## Coordinator Issues

### Won't Start

**Port already in use:**
```powershell
# Find process using port 50051
netstat -ano | findstr :50051
# Kill it
taskkill /PID <pid> /F
```

**Database locked:**
```powershell
# Ensure no other coordinator using same DB
# Check for stale .db-wal, .db-shm files
del data\neuron.db-wal, data\neuron.db-shm
```

**TLS certificate errors:**
```powershell
# Verify cert files exist and are readable
Test-Path ./certs/coordinator.crt
Test-Path ./certs/coordinator.key
# Check cert validity
openssl x509 -in ./certs/coordinator.crt -text -noout
```

### High Memory/CPU

**Check active jobs:**
```bash
curl http://coord:8080/api/jobs | jq '.[] | select(.status=="RUNNING")'
```

**Worker stuck:**
```bash
# Check worker status
curl http://coord:8080/api/workers | jq '.[] | select(.status=="ONLINE")'
```

### Database Issues

**Corrupted SQLite:**
```powershell
# Backup first!
copy data\neuron.db data\neuron.db.backup
# Try repair
sqlite3 data\neuron.db ".recover" | sqlite3 data\neuron.db.repaired
move data\neuron.db.repaired data\neuron.db
```

---

## Worker Issues

### Can't Connect to Coordinator

**Network:**
```powershell
# Test basic connectivity
Test-NetConnection -ComputerName 192.168.1.10 -Port 50051

# Check firewall
Get-NetFirewallRule -DisplayName "*neuron*" | ft Name, Enabled, Action
```

**TLS Errors:**
```
x509: certificate signed by unknown authority
â†’ Worker missing CA cert (--tls-ca-file)
x509: certificate has expired or is not yet valid
â†’ Cert expired or clock skew (check system time)
x509: cannot validate certificate for <IP>
â†’ Cert SAN doesn't match coordinator address
```

**Authentication:**
```
rpc error: code = Unauthenticated desc = invalid authentication token
â†’ neuron_AUTH_TOKEN mismatch between worker and coordinator
```

### Worker Won't Register

**Duplicate ID:**
```
rpc error: code = AlreadyExists desc = worker worker-1 already registered
â†’ Use unique --id per worker
```

**Capacity issues:**
```
â†’ Check --slots matches coordinator's MaxConcurrentTasks expectation
```

### Tasks Not Executing

**No eligible workers:**
- Check worker `SupportedTaskTypes` matches job `TaskType`
- Verify worker has available slots (`AvailableSlots > 0`)
- Check worker status is ONLINE

**Task type mismatch:**
```bash
# Check supported types
curl http://coord:8080/api/task-types
# Check job task type
curl http://coord:8080/api/jobs/<job_id> | jq '.job_type'
```

---

## Dashboard Issues

### Dashboard Won't Load

**Blank page:**
- Check browser console (F12) for JS errors
- Verify `web/templates/` embedded in binary
- Check coordinator logs for template errors

**WebSocket disconnected:**
```
WebSocket connection to 'ws://...' failed:
â†’ Check origin header (must be same-origin or localhost)
â†’ Check coordinator logs for "WebSocket upgrade failed"
```

### Authentication Problems

**Login fails:**
```powershell
# Check if admin user exists
.\bin\neuronctl auth list-users

# Reset admin password
.\bin\neuronctl auth reset-password --username admin --new-password "NewPass123"
```

**Session expires quickly:**
- Check `SessionTTL` config (default 24h)
- Verify system clock synchronized

**CSRF errors:**
```
CSRF validation failed
â†’ Include X-CSRF-Token header from login response
â†’ Or form field csrf_token
```

### Missing Data

**No workers shown:**
- Workers not registered or heartbeating
- Check coordinator logs for "Worker registered"

**No jobs shown:**
- Jobs submitted via old API (`/api/jobs`) vs new (`/api/workloads`)
- Check job status filter

---

## Job/Task Issues

### Jobs Stuck in QUEUED

**No eligible workers:**
```bash
# Check worker capacity
curl http://coord:8080/api/workers | jq '.[] | select(.available_slots > 0)'

# Check task type support
curl http://coord:8080/api/task-types
```

**Fair-share starvation:**
- Low share weight jobs wait behind high-weight jobs
- Check `share_weight` and `virtual_runtime` in job details

### Jobs Stuck in RUNNING

**Tasks not completing:**
- Check worker logs for task execution errors
- Verify task handler registered for task type
- Check lease duration vs task execution time

**Lease expiration:**
```
Task lease expired before completion
â†’ Increase --lease-duration
â†’ Enable checkpointing for long tasks
```

### Jobs FAILED

**Common errors:**
- `Unsupported task type` â†’ Worker missing handler
- `Lease mismatch` â†’ Worker submitted result for wrong/old lease
- `Checkpoint sequence not increasing` â†’ Worker bug in checkpointing
- `Task payload too large` â†’ Exceeds 32MB limit

---

## TLS/mTLS Issues

### Certificate Problems

**Generate new certs:**
```powershell
.\scripts\generate-certs.ps1 -CertDir ./certs -ClusterName "my-cluster"
```

**Verify certificate chain:**
```powershell
# Check CA cert
openssl x509 -in ./certs/ca.crt -text -noout

# Check worker cert
openssl x509 -in ./certs/worker-1.crt -text -noout

# Verify chain
openssl verify -CAfile ./certs/ca.crt ./certs/worker-1.crt
```

**Common errors:**
| Error | Fix |
|-------|-----|
| `certificate signed by unknown authority` | Use correct CA file (`--tls-ca-file`) |
| `certificate has expired` | Regenerate certs, sync clocks |
| `IP address not in SAN` | Regenerate with correct SANs |
| `certificate not valid for hostname` | Use IP in SAN or match CN |

### mTLS Enrollment

**Pairing code expired:**
- Codes expire in 10 minutes by default
- Generate new code: `.\bin\neuronctl enrollment create --worker-id X`

**Pairing code already used:**
- Codes are single-use; generate new one

**Enrollment rejected:**
- Admin must approve in dashboard Security â†’ Workers
- Check coordinator logs for "Enrollment authorized"

---

## Performance Issues

### Slow Job Completion

**Check:**
1. Worker CPU/memory utilization (dashboard shows %)
2. Network latency between worker and coordinator
3. Task size vs worker capacity
4. Fair-share scheduling (low weight jobs wait)

**Optimize:**
- Increase worker slots (`--slots`)
- Increase lease duration for long tasks
- Enable checkpointing for fault tolerance
- Balance share weights across jobs

### High Coordinator Load

**Symptoms:** High CPU, slow API responses
**Causes:**
- Too many heartbeats (reduce `--heartbeat-interval`)
- Too many jobs/tasks (consider partitioning)
- SQLite contention (single writer)

---

## Security Issues

### Authentication Failures

**Admin locked out:**
```powershell
# Direct database fix (coordinator stopped)
sqlite3 data\neuron.db "UPDATE users SET password_hash='$2a$12$...' WHERE username='admin'"
# Or recreate:
.\bin\neuronctl auth create-admin --username admin2 --password "NewPass123"
```

### Audit Log Issues

**Log not writing:**
- Check `--audit-log-path` directory writable
- Verify disk space
- Check file permissions

**Log too large:**
- Configure rotation in `AuditLogger` (max 100MB default)
- Archive old logs periodically

---

## Debugging Tips

### Enable Debug Logging

```powershell
$env:neuron_LOG_LEVEL = "debug"
.\bin\neuron-coordinator.exe ...
```

### Key Log Messages

| Message | Meaning |
|---------|---------|
| `Worker registered` | Worker successfully joined |
| `Lease created` | Task assigned to worker |
| `Task completed` | Worker finished task |
| `Worker marked as suspect/offline` | Heartbeat missed |
| `Lease expired, requeueing task` | Task will be retried |
| `Checkpoint saved` | Worker sent progress |
| `Job finalized` | All tasks done |
| `TLS handshake failed` | Certificate/auth issue |

### Useful Commands

```bash
# Live tail coordinator logs
Get-Content -Path .\coordinator.log -Wait -Tail 50

# Check worker status
curl -s http://coord:8080/api/workers | jq '.[] | {id: .worker_id, status: .status, slots: .available_slots}'

# Check job details
curl -s http://coord:8080/api/jobs/<job_id> | jq '.'

# Test worker connectivity
Test-NetConnection -ComputerName <coord_ip> -Port 50051

# Verify certs
openssl x509 -in ./certs/coordinator.crt -text -noout | grep -A2 "Subject:"
```

---

## Getting Help

1. **Check logs first** â€” Most issues leave traces
2. **Enable debug logging** â€” Reproduce with `$env:neuron_LOG_LEVEL="debug"`
3. **Check GitHub issues** â€” Search existing reports
4. **Minimal reproduction** â€” Smallest config that reproduces issue
5. **Include**: OS, Go version, NEURON version, config, logs, steps to reproduce

---

## Known Limitations (Not Bugs)

| Behavior | Reason |
|----------|--------|
| Race detector unavailable | Windows lacks 64-bit GCC |
| No dynamic plugin loading | Security/stability; use build-time registration |
| No asset distribution to workers | Planned for future milestone |
| DAG not execution-gated | Scheduler complexity; planned |
| mDNS over Wi-Fi unreliable | OS/network dependent; use manual fallback |
| Dashboard HTTPS requires coordinator TLS | Single cert for both gRPC and HTTP |
| No automated cert rotation | Manual process; planned for future |
