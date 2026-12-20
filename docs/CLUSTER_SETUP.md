# NEURON Cluster Setup Guide

## Overview

This guide covers setting up a NEURON Cluster with varying levels of security, from development mode to production-ready TLS/mTLS deployments.

## Prerequisites

- **Go 1.23+** (for building from source)
- **PowerShell 5.1+** or **PowerShell 7+** (for build scripts)
- **Windows 10/11, Linux, or macOS** (tested on Windows)
- **Same LAN** for multi-machine clusters

## Build

```powershell
cd D:\Projects\neuron
.\scripts\build.ps1
```

Outputs in `bin/`:
- `neuron-coordinator.exe`
- `neuron-worker.exe`
- `neuronctl.exe` (CLI tool)

---

## Mode 1: Insecure Development (Single Machine)

**Use for:** Local testing, CI/CD, development

```powershell
# Terminal 1: Coordinator
$env:neuron_AUTH_TOKEN = "dev-token"
.\bin\neuron-coordinator.exe `
  --grpc-listen=127.0.0.1:50051 `
  --http-listen=127.0.0.1:18080 `
  --database-path=./data/dev.db `
  --auth-token=$env:neuron_AUTH_TOKEN

# Terminal 2: Worker 1
.\bin\neuron-worker.exe `
  --coordinator=127.0.0.1:50051 `
  --auth-token=dev-token `
  --id=worker-1 --slots=2

# Terminal 3: Worker 2
.\bin\neuron-worker.exe `
  --coordinator=127.0.0.1:50051 `
  --auth-token=dev-token `
  --id=worker-2 --slots=2
```

**Access:** Dashboard at `http://127.0.0.1:18080`

---

## Mode 2: LAN Development (Multiple Machines, Plaintext)

**Use for:** Trusted LAN testing without certificate management

### Coordinator (Laptop 1)

```powershell
$env:neuron_AUTH_TOKEN = "shared-lan-token"
.\bin\neuron-coordinator.exe `
  --grpc-listen=0.0.0.0:50051 `
  --http-listen=127.0.0.1:8080 `
  --database-path=./data/lan.db `
  --auth-token=$env:neuron_AUTH_TOKEN
```

**Firewall:** Allow port 50051 (Private profile, LocalSubnet)

### Workers (Laptops 2-4)

```powershell
# Worker 1
$env:neuron_AUTH_TOKEN = "shared-lan-token"
.\bin\neuron-worker.exe `
  --coordinator=192.168.1.10:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN `
  --id=worker-1 --slots=2
```

### Dashboard Access

- **Coordinator laptop only:** `http://127.0.0.1:8080`
- **Remote access:** Not available in plaintext mode (security restriction)

---

## Mode 3: Production LAN (TLS/mTLS, M13)

**Use for:** Any real deployment with security requirements

### 1. Generate Certificates

```powershell
# On coordinator machine (run once)
.\scripts\generate-certs.ps1 -CertDir ./certs -ClusterName "my-cluster"

# Output in ./certs/:
# ca.crt, ca.key              # Cluster CA (10-year)
# coordinator.crt, coordinator.key
# worker-1.crt, worker-1.key
# worker-2.crt, worker-2.key
# ... (one pair per worker)
```

### 2. Start Coordinator with TLS

```powershell
$env:neuron_AUTH_TOKEN = "strong-production-token"
.\bin\neuron-coordinator.exe `
  --grpc-listen=0.0.0.0:50051 `
  --http-listen=0.0.0.0:8080 `
  --database-path=./data/prod.db `
  --auth-token=$env:neuron_AUTH_TOKEN `
  --tls-enabled=true `
  --tls-cert-file=./certs/coordinator.crt `
  --tls-key-file=./certs/coordinator.key `
  --tls-client-ca-file=./certs/ca.crt `
  --tls-cert-dir=./certs `
  --require-mtls=true
```

**Firewall:** Allow ports 50051 (gRPC) and 8080 (HTTP) on Private profile, LocalSubnet

### 3. Worker Enrollment

For each worker, administrator creates a pairing code:

```powershell
# Via CLI (requires admin session)
.\bin\neuronctl enrollment create --worker-id worker-1 --cluster my-cluster --ttl 10m

# Output: pairing code (e.g., "A1B2-C3D4-E5F6")
```

Worker uses pairing code to enroll and receive certificate:

```powershell
# On worker machine
$env:neuron_AUTH_TOKEN = "shared-enrollment-token"
.\bin\neuron-worker.exe `
  --coordinator=192.168.1.10:50051 `
  --auth-token=$env:neuron_AUTH_TOKEN `
  --id=worker-1 --slots=2 `
  --pairing-code=A1B2-C3D4-E5F6 `
  --tls-ca-file=./certs/ca.crt

# Worker enrolls, receives certificate, saves to certs/worker-1.crt/key
# Subsequent starts use saved certificates:
.\bin\neuron-worker.exe `
  --coordinator=192.168.1.10:50051 `
  --auth-token=test-token `
  --id=worker-1 --slots=2 `
  --tls-cert-file=./certs/worker-1.crt `
  --tls-key-file=./certs/worker-1.key `
  --tls-ca-file=./certs/ca.crt
```

### 4. Dashboard Authentication

```powershell
# Create admin user (first run only)
.\bin\neuronctl auth create-admin --username admin --password "SecurePass123"

# Login
$login = Invoke-RestMethod -Uri "https://192.168.1.10:8080/api/auth/login" -Method POST `
  -ContentType "application/json" `
  -Body '{"username": "admin", "password": "SecurePass123"}' `
  -SkipCertificateCheck  # For self-signed certs

$sessionCookie = $login.session_id

# Use in subsequent requests
$headers = @{ Cookie = "neuron_session=$sessionCookie" }
Invoke-RestMethod -Uri "https://192.168.1.10:8080/api/cluster" -Headers $headers
```

---

## Certificate Management

### Certificate Locations

```
certs/
â”œâ”€â”€ ca.crt, ca.key              # Cluster CA (keep secure!)
â”œâ”€â”€ coordinator.crt, .key       # Coordinator server cert
â”œâ”€â”€ worker-1.crt, .key          # Worker 1 cert
â”œâ”€â”€ worker-2.crt, .key
â””â”€â”€ ...
```

### Certificate Rotation

```powershell
# Rotate worker certificate (admin action)
.\bin\neuronctl worker rotate-cert --worker-id worker-1

# Revoke worker (emergency)
.\bin\neuronctl worker revoke --worker-id worker-1 --reason "Compromised"
```

### Certificate Expiry

- **CA**: 10 years
- **Coordinator**: 1 year (renew before expiry)
- **Workers**: 1 year (auto-renewal on enrollment)

Monitor with: `.\bin\neuronctl certs list --expiring-within 30d`

---

## Network Configuration

### Firewall Rules

| Role | Ports | Profile | Scope |
|------|-------|---------|-------|
| Coordinator gRPC | 50051 | Private | LocalSubnet |
| Coordinator HTTP | 8080 | Private | LocalSubnet |
| Worker â†’ Coordinator | 50051 | Private | LocalSubnet |

### mDNS Discovery

- UDP port 5353 for coordinator advertisement/discovery
- Enable on Private network profile only

---

## Troubleshooting

### Common Issues

| Symptom | Cause | Fix |
|---------|-------|-----|
| "Authentication required" | Missing/invalid cookie | Login via `/api/auth/login` |
| "CSRF validation failed" | Missing X-CSRF-Token header | Include token from login response |
| "TLS handshake failed" | Cert/CA mismatch | Verify cert files, CA chain |
| "Worker enrollment failed" | Pairing code expired/used | Generate new pairing code |
| "Certificate verify failed" | CA mismatch/expired | Regenerate certs, check expiry |
| "Insecure mode not allowed" | --insecure-dev-mode=false | Enable explicitly for dev |

### Logs

```powershell
# Coordinator logs (debug)
$env:neuron_LOG_LEVEL = "debug"
.\bin\neuron-coordinator.exe ...

# Worker logs
$env:neuron_LOG_LEVEL = "debug"
.\bin\neuron-worker.exe ...
```

### Debug Endpoints

- `GET /api/health` â€” Coordinator health
- `GET /api/cluster` â€” Cluster status (requires auth)
- `GET /api/workers` â€” Worker list (requires auth)
- `GET /api/auth/whoami` â€” Current session info (requires auth)

---

## Security Checklist

Before production deployment:

- [ ] TLS enabled on coordinator (`--tls-enabled=true`)
- [ ] mTLS required for workers (`--require-mtls=true`)
- [ ] Valid certificates (not expired, correct CN/SAN)
- [ ] CA certificate distributed to all workers
- [ ] Strong auth token (`neuron_AUTH_TOKEN` = 32+ random chars)
- [ ] Dashboard admin user created with strong password
- [ ] Dashboard HTTPS enabled (coordinator TLS covers HTTP too)
- [ ] Insecure dev mode DISABLED (`--insecure-dev-mode=false`)
- [ ] Firewall rules allow only LocalSubnet on Private profile
- [ ] Audit log path configured (`--audit-log-path`)
- [ ] Certificate expiry monitoring configured
- [ ] Admin users limited (principle of least privilege)
- [ ] Adapter trust reviewed (only necessary adapters trusted)
- [ ] Execution policy configured (allowlists, limits)
- [ ] Audit log retention policy defined
