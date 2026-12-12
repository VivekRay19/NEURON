<#
.SYNOPSIS
    Test LAN connectivity for NEXUS cluster deployment.
.DESCRIPTION
    Helps verify network configuration before deploying NEXUS coordinator and workers.
    Run this script on each laptop to diagnose connectivity issues.
#>

param(
    [string]$CoordinatorIP = "",
    [int]$CoordinatorGrpcPort = 50051,
    [int]$CoordinatorHttpPort = 8080
)

$ErrorActionPreference = "Stop"

Write-Host "=== NEXUS LAN Connectivity Test ===" -ForegroundColor Cyan
Write-Host ""

# Get local IP configuration
Write-Host "--- Local Network Configuration ---" -ForegroundColor Yellow
$adapters = Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.IPv4Address.IPAddress -ne $null }
foreach ($adapter in $adapters) {
    Write-Host "Interface: $($adapter.InterfaceAlias)" -ForegroundColor Gray
    foreach ($ip in $adapter.IPv4Address) {
        Write-Host "  IPv4 Address: $($ip.IPAddress)/$($ip.PrefixLength)" -ForegroundColor Gray
    }
    Write-Host "  Default Gateway: $($adapter.IPv4DefaultGateway.NextHop)" -ForegroundColor Gray
    Write-Host "  DNS Servers: $($adapter.DnsServer -join ', ')" -ForegroundColor Gray
}
Write-Host ""

# If coordinator IP provided, test connectivity
if ($CoordinatorIP) {
    Write-Host "--- Testing Connectivity to Coordinator ($CoordinatorIP) ---" -ForegroundColor Yellow
    
    # Test ping
    Write-Host "Testing ICMP ping..." -ForegroundColor Gray
    $pingResult = Test-Connection -ComputerName $CoordinatorIP -Count 3 -Quiet
    if ($pingResult) {
        Write-Host "  Ping: SUCCESS" -ForegroundColor Green
    } else {
        Write-Host "  Ping: FAILED (may be blocked by firewall)" -ForegroundColor Yellow
    }
    
    # Test TCP port 50051 (gRPC)
    Write-Host "Testing TCP port $CoordinatorGrpcPort (gRPC)..." -ForegroundColor Gray
    $tcpGrpc = Test-NetConnection -ComputerName $CoordinatorIP -Port $CoordinatorGrpcPort -InformationLevel Quiet
    if ($tcpGrpc) {
        Write-Host "  Port $CoordinatorGrpcPort: OPEN" -ForegroundColor Green
    } else {
        Write-Host "  Port $CoordinatorGrpcPort: CLOSED or FILTERED" -ForegroundColor Red
    }
    
    # Test TCP port 8080 (HTTP)
    Write-Host "Testing TCP port $CoordinatorHttpPort (HTTP)..." -ForegroundColor Gray
    $tcpHttp = Test-NetConnection -ComputerName $CoordinatorIP -Port $CoordinatorHttpPort -InformationLevel Quiet
    if ($tcpHttp) {
        Write-Host "  Port $CoordinatorHttpPort: OPEN" -ForegroundColor Green
    } else {
        Write-Host "  Port $CoordinatorHttpPort: CLOSED or FILTERED" -ForegroundColor Yellow
    }
    
    Write-Host ""
    Write-Host "--- Firewall Status ---" -ForegroundColor Yellow
    $fwProfile = Get-NetFirewallProfile -Profile Private
    Write-Host "Private Profile Enabled: $($fwProfile.Enabled)" -ForegroundColor Gray
    
    # Check for NEXUS firewall rules
    $nexusRules = Get-NetFirewallRule -DisplayName "*NEXUS*" -ErrorAction SilentlyContinue
    if ($nexusRules) {
        Write-Host "NEXUS Firewall Rules Found:" -ForegroundColor Green
        foreach ($rule in $nexusRules) {
            Write-Host "  $($rule.DisplayName) - Enabled: $($rule.Enabled), Action: $($rule.Action), Direction: $($rule.Direction), Port: $($rule.LocalPort)" -ForegroundColor Gray
        }
    } else {
        Write-Host "No NEXUS firewall rules found. You may need to create them." -ForegroundColor Yellow
        Write-Host "Run as Administrator:" -ForegroundColor Gray
        Write-Host "  New-NetFirewallRule -DisplayName 'NEXUS gRPC Coordinator' -Direction Inbound -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private" -ForegroundColor Gray
    }
    
    Write-Host ""
    
    # Overall assessment
    Write-Host "--- Assessment ---" -ForegroundColor Yellow
    if ($tcpGrpc) {
        Write-Host "✓ Coordinator gRPC port is reachable - workers should be able to connect" -ForegroundColor Green
    } else {
        Write-Host "✗ Coordinator gRPC port is NOT reachable - check firewall and coordinator binding" -ForegroundColor Red
    }
} else {
    Write-Host "--- Usage ---" -ForegroundColor Yellow
    Write-Host "To test connectivity to a coordinator, run:" -ForegroundColor Gray
    Write-Host "  .\scripts\test-lan-connectivity.ps1 -CoordinatorIP 192.168.1.10" -ForegroundColor Gray
    Write-Host "" -ForegroundColor Gray
    Write-Host "Replace 192.168.1.10 with the actual LAN IP of your coordinator laptop." -ForegroundColor Gray
}

Write-Host ""
Write-Host "=== Next Steps ===" -ForegroundColor Cyan
Write-Host "1. On coordinator laptop: Run .\scripts\start-coordinator.ps1 -AuthToken <your-token>" -ForegroundColor Gray
Write-Host "2. On worker laptops: Run .\scripts\start-worker.ps1 -WorkerId worker-1 -CoordinatorAddress <coordinator-ip>:50051 -AuthToken <your-token>" -ForegroundColor Gray
Write-Host "3. Verify workers appear in dashboard at http://localhost:8080 (on coordinator laptop)" -ForegroundColor Gray