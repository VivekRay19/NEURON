# NEXUS Security Documentation

**Version**: Milestone 5  
**Status**: Implementation complete, physical validation pending

---

## 1. Authentication

### 1.1 Shared-Token Authentication

NEXUS uses a shared secret token for authentication between workers and the coordinator.

- **Token length**: Minimum 32 characters recommended
- **Generation**: Use cryptographically secure random generator
- **Distribution**: Must be identical on all machines (coordinator + workers)
- **Transmission**: Via gRPC metadata header `authorization: Bearer <token>`

### 1.2 Token Configuration

```powershell
# Environment variable (recommended)
$env:NEXUS_AUTH_TOKEN = "your-generated-secure-token"

# Or command-line flag
--auth-token=your-generated-secure-token
```

### 1.3 Token Generation

```powershell
# Generate secure token (32 bytes = 256 bits)
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))

# Alternative using OpenSSL (if available)
openssl rand -base64 32
```

---

## 2. Transport Security

### 2.1 Current Implementation

⚠️ **IMPORTANT LIMITATION**: The current gRPC implementation uses **insecure (plaintext) transport**.

- Tokens are transmitted **unencrypted** over the network
- No TLS/mTLS encryption
- No certificate validation
- Suitable **ONLY** for trusted private LAN environments

### 2.2 Network Trust Requirements

The plaintext transport is only acceptable when:

1. **All machines** are on the same trusted private Wi-Fi network
2. **No untrusted devices** have access to the network segment
3. **Network is isolated** from guest networks, public Wi-Fi, or internet
4. **Physical access** to network infrastructure is controlled

### 2.3 Production Requirements

For any production or untrusted network deployment, the following MUST be implemented:

- [ ] TLS 1.3 for gRPC connections
- [ ] mTLS (mutual TLS) for worker-coordinator authentication
- [ ] Certificate rotation mechanism
- [ ] Certificate authority management
- [ ] Network segmentation (VLANs, firewall rules)

---

## 3. Dashboard Security

### 3.1 HTTP API Restrictions

- **Default bind address**: `127.0.0.1:8080` (localhost only)
- **CORS policy**: Only allows `http://localhost` and `http://127.0.0.1` origins
- **No external LAN access** by default
- **No authentication** on HTTP endpoints (relies on network isolation)

### 3.2 WebSocket Security

- **Origin validation**: Only accepts connections from `http://localhost` and `http://127.0.0.1`
- **No token authentication** on WebSocket upgrade
- **Relies on** same-origin policy and network isolation

### 3.3 Remote Dashboard Access

If remote dashboard access is required:

1. **SSH Tunnel** (recommended):
   ```powershell
   # From remote machine
   ssh -L 8080:localhost:8080 user@coordinator-laptop
   # Then access http://localhost:8080
   ```

2. **VPN**: Connect to the same private network via VPN

3. **Reverse Proxy with Auth** (future enhancement):
   - Add authentication layer (OAuth, basic auth, etc.)
   - Enable HTTPS with valid certificates

---

## 4. Firewall Configuration

### 4.1 Coordinator Machine (Required)

```powershell
# Run as Administrator

# gRPC port - restrict to local subnet
New-NetFirewallRule `
  -DisplayName "NEXUS Coordinator gRPC" `
  -Direction Inbound `
  -Protocol TCP `
  -LocalPort 50051 `
  -Action Allow `
  -Profile Private `
  -RemoteAddress LocalSubnet
```

### 4.2 Worker Machines

No inbound firewall rules required. Workers initiate outbound connections to coordinator.

### 4.3 Dashboard Port (8080)

**Do NOT create inbound firewall rule for port 8080** unless:
- You have implemented dashboard authentication
- You are using HTTPS with valid certificates
- You understand the security implications

Default configuration: Dashboard listens on `127.0.0.1:8080` (localhost only).

---

## 5. Secret Management

### 5.1 Token Storage

- **Never commit** real tokens to version control
- **Never log** authentication tokens
- **Rotate tokens** periodically (recommended: every 90 days)
- **Use environment variables** for runtime configuration

### 5.2 Git Ignore Configuration

The following are excluded from version control:
- `configs/config.yaml` (local configuration with real tokens)
- `.env` files
- `*.key`, `*.pem` (certificates)
- `data/*.db` (databases)
- `bin/` (compiled binaries)

### 5.3 go.sum

`go.sum` **IS version-controlled** for reproducible dependency verification.

---

## 6. Known Security Limitations

| Limitation | Severity | Mitigation |
|------------|----------|------------|
| Plaintext gRPC | High | Use only on trusted private LAN |
| No TLS/mTLS | High | Implement for production |
| No dashboard auth | Medium | Restrict to localhost, use SSH tunnel |
| Static shared token | Medium | Rotate periodically, use env vars |
| No audit logging | Low | Add structured audit logs |
| No rate limiting | Low | Add gRPC interceptors for rate limiting |

---

## 7. Security Checklist for Physical Deployment

Before deploying to physical laptops:

- [ ] Generate secure random token (32+ chars)
- [ ] Set `NEXUS_AUTH_TOKEN` on all 4 machines
- [ ] Configure Windows Firewall on coordinator (port 50051, Private profile, LocalSubnet)
- [ ] Verify dashboard listens on `127.0.0.1:8080` only
- [ ] Verify no firewall rule for port 8080 inbound
- [ ] Test connectivity with `scripts/test-lan-connectivity.ps1`
- [ ] Verify workers can connect to coordinator LAN IP:50051
- [ ] Confirm no token appears in logs or console output
- [ ] Document token rotation procedure for team

---

## 8. Incident Response

If token is compromised:

1. **Immediately** generate new token
2. **Update** `NEXUS_AUTH_TOKEN` on all machines
3. **Restart** coordinator and all workers
4. **Review** logs for unauthorized access
5. **Rotate** any other shared secrets

---

## 9. Future Security Enhancements

Planned for future milestones:

1. **TLS/mTLS for gRPC** - Encrypt all inter-node communication
2. **Dashboard Authentication** - OAuth2/OIDC or API key auth
3. **Audit Logging** - Structured security event logging
4. **Rate Limiting** - gRPC interceptors for DoS protection
5. **Certificate Management** - Automated cert rotation
6. **Role-Based Access** - Different permissions for workers/operators