<#
.SYNOPSIS
    Start a complete NEXUS cluster (coordinator + workers) on a single machine for testing.
.DESCRIPTION
    Launches the coordinator and multiple workers in separate PowerShell windows.
    This is for local development and testing only. For physical deployment,
    run start-coordinator.ps1 on the coordinator machine and start-worker.ps1 on each worker machine.
#>

param(
    [string]$ConfigFile = "configs\config.yaml",
    [int]$WorkerCount = 3,
    [string]$CoordinatorGrpcListen = "0.0.0.0:50051",
    [string]$CoordinatorHttpListen = "0.0.0.0:8080",
    [string]$DatabasePath = "data\nexus.db"
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition | Split-Path -Parent
Set-Location $ProjectRoot

# Check if binaries exist
$CoordExe = "bin\nexus-coordinator.exe"
$WorkerExe = "bin\nexus-worker.exe"

if (-not (Test-Path $CoordExe) -or -not (Test-Path $WorkerExe)) {
    Write-Error "Binaries not found. Run .\scripts\build.ps1 first."
    exit 1
}

# Read auth token from config if available
$AuthToken = ""
if (Test-Path $ConfigFile) {
    $config = Get-Content $ConfigFile | ConvertFrom-Yaml
    $AuthToken = $config.coordinator.auth_token
}

Write-Host "=== Starting NEXUS Local Cluster ===" -ForegroundColor Cyan
Write-Host "Workers: $WorkerCount" -ForegroundColor Gray
Write-Host ""

# Start coordinator in a new window
$CoordArgs = "--grpc-listen=$CoordinatorGrpcListen --http-listen=$CoordinatorHttpListen --database-path=$DatabasePath"
if ($AuthToken) { $CoordArgs += " --auth-token=$AuthToken" }

Write-Host "Starting Coordinator..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$ProjectRoot'; & '$CoordExe' $CoordArgs" -WindowStyle Normal

# Wait for coordinator to start
Start-Sleep -Seconds 3

# Start workers in separate windows
for ($i = 1; $i -le $WorkerCount; $i++) {
    $WorkerId = "worker-$i"
    $WorkerArgs = "--id=$WorkerId --coordinator=localhost:50051 --slots=2"
    if ($AuthToken) { $WorkerArgs += " --auth-token=$AuthToken" }
    
    Write-Host "Starting $WorkerId..." -ForegroundColor Yellow
    Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$ProjectRoot'; & '$WorkerExe' $WorkerArgs" -WindowStyle Normal
    Start-Sleep -Seconds 1
}

Write-Host "`n=== Cluster Started ===" -ForegroundColor Green
Write-Host "Coordinator gRPC: $CoordinatorGrpcListen" -ForegroundColor Gray
Write-Host "Coordinator HTTP: $CoordinatorHttpListen" -ForegroundColor Gray
Write-Host "Dashboard: http://localhost:8080" -ForegroundColor Cyan
Write-Host ""
Write-Host "Each component runs in its own PowerShell window." -ForegroundColor Gray
Write-Host "Close the windows to stop the cluster." -ForegroundColor Gray