<#
.SYNOPSIS
    Start the NEXUS Coordinator.
.DESCRIPTION
    Launches the coordinator with the specified configuration.
    Authentication token must be provided via --auth-token parameter or NEXUS_AUTH_TOKEN environment variable.
#>

param(
    [string]$GrpcListen = "0.0.0.0:50051",
    [string]$HttpListen = "127.0.0.1:8080",
    [string]$DatabasePath = "data\nexus.db",
    [string]$AuthToken = "",
    [int]$HeartbeatInterval = 5,
    [int]$LeaseDuration = 20,
    [int]$MaxRetries = 3,
    [int]$WorkerSuspectSec = 10,
    [int]$WorkerOfflineSec = 15
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition | Split-Path -Parent
Set-Location $ProjectRoot

$ExePath = "bin\nexus-coordinator.exe"
if (-not (Test-Path $ExePath)) {
    Write-Error "Coordinator executable not found at $ExePath. Run .\scripts\build.ps1 first."
    exit 1
}

# Get auth token from environment if not provided
if (-not $AuthToken) {
    $AuthToken = $env:NEXUS_AUTH_TOKEN
}

if (-not $AuthToken) {
    Write-Error "Authentication token required. Provide via --AuthToken parameter or set NEXUS_AUTH_TOKEN environment variable."
    exit 1
}

# Build arguments
$Args = @()
$Args += "--grpc-listen=$GrpcListen"
$Args += "--http-listen=$HttpListen"
$Args += "--database-path=$DatabasePath"
$Args += "--auth-token=$AuthToken"
$Args += "--heartbeat-interval=$HeartbeatInterval"
$Args += "--lease-duration=$LeaseDuration"
$Args += "--max-retries=$MaxRetries"
$Args += "--worker-suspect-sec=$WorkerSuspectSec"
$Args += "--worker-offline-sec=$WorkerOfflineSec"

Write-Host "Starting NEXUS Coordinator..." -ForegroundColor Cyan
Write-Host "gRPC: $GrpcListen" -ForegroundColor Gray
Write-Host "HTTP: $HttpListen" -ForegroundColor Gray
Write-Host "Database: $DatabasePath" -ForegroundColor Gray
Write-Host ""

& $ExePath @Args