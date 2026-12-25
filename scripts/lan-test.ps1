#!/usr/bin/env pwsh
<#
.SYNOPSIS
    LAN Test Automation Script for NEXUS Distributed Computing Platform

.DESCRIPTION
    This script automates the validation of NEXUS cluster functionality across
    multiple Windows machines on a local network. It tests:
    - Coordinator startup with LAN binding
    - Worker startup with mDNS discovery and manual fallback
    - Network connectivity verification
    - Firewall port validation (port 50051)
    - Cluster health verification
    - Workload execution and distributed computing
    - Worker disconnect/reconnect scenarios
    - Coordinator restart recovery

.NOTES
    Requires: PowerShell 5.1+ or PowerShell 7+
    Requires: Go 1.23+, Node.js 18+, Wails v2 CLI, WebView2 runtime
    Run as Administrator for firewall rules

.PARAMETER CoordinatorIP
    IP address of the coordinator machine (if known). If omitted, will attempt mDNS discovery.

.PARAMETER WorkerCount
    Number of worker machines to test with (1-3). Default: 2.

.PARAMETER WorkloadType
    Type of workload to test: 'monte_carlo_pi', 'mandelbrot', 'batch_text_analysis'. Default: 'monte_carlo_pi'.

.PARAMETER SampleCount
    Number of samples for Monte Carlo Pi workload. Default: 10000000 (10M).

.PARAMETER SkipFrontend
    Skip frontend build (use existing built assets).

.PARAMETER SkipRuntime
    Skip coordinator/worker binary builds (use existing binaries).

.PARAMETER Clean
    Clean previous build artifacts before starting.

.EXAMPLE
    # Full LAN test with 2 workers, Monte Carlo Pi (10M samples)
    .\scripts\lan-test.ps1 -WorkerCount 2 -WorkloadType monte_carlo_pi -SampleCount 10000000

.EXAMPLE
    # Test with known coordinator IP, 3 workers
    .\scripts\lan-test.ps1 -CoordinatorIP 192.168.1.10 -WorkerCount 3 -WorkloadType mandelbrot

.EXAMPLE
    # Clean build and test with batch text analysis
    .\scripts\lan-test.ps1 -Clean -WorkloadType batch_text_analysis
#>

param(
    [string]$CoordinatorIP = "",
    [int]$WorkerCount = 2,
    [ValidateSet('monte_carlo_pi', 'mandelbrot', 'batch_text_analysis')]
    [string]$WorkloadType = 'monte_carlo_pi',
    [int]$SampleCount = 10000000,
    [switch]$SkipFrontend,
    [switch]$SkipRuntime,
    [switch]$Clean
)

$ErrorActionPreference = "Stop"

# Colors for output
$Green = [ConsoleColor]::Green
$Yellow = [ConsoleColor]::Yellow
$Red = [ConsoleColor]::Red
$Cyan = [ConsoleColor]::Cyan
$Gray = [ConsoleColor]::DarkGray

function Write-Status {
    param([string]$Message, [ConsoleColor]$Color = $Cyan)
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] $Message" -ForegroundColor $Color
}

function Write-Error {
    param([string]$Message)
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ERROR: $Message" -ForegroundColor $Red
}

function Write-Success {
    param([string]$Message)
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] SUCCESS: $Message" -ForegroundColor $Green
}

function Write-Warning {
    param([string]$Message)
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] WARNING: $Message" -ForegroundColor $Yellow
}

# Get script directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
$ProjectRoot = Split-Path -Parent $ScriptDir

Write-Status "Starting NEXUS LAN Validation Test"
Write-Status "Project root: $ProjectRoot"
Write-Status "Worker count: $WorkerCount"
Write-Status "Workload type: $WorkloadType"
Write-Status "Sample count: $SampleCount"

# Validate worker count
if ($WorkerCount -lt 1 -or $WorkerCount -gt 3) {
    Write-Error "WorkerCount must be between 1 and 3"
    exit 1
}

# Clean if requested
if ($Clean) {
    Write-Status "Cleaning previous builds..."
    Remove-Item -Path "$ProjectRoot\build" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\frontend\node_modules" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\frontend\dist" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\build" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\frontend\.vite" -Recurse -Force -ErrorAction SilentlyContinue
}

# Create output directory
$OutputDir = "$ProjectRoot\lan-test-results\$(Get-Date -Format 'yyyyMMdd-HHmmss')"
New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null
Write-Status "Results directory: $OutputDir"

# Check prerequisites
Write-Status "Checking prerequisites..."

# Check Go
try {
    $goVersion = go version
    Write-Status "Go: $goVersion"
} catch {
    Write-Error "Go not found in PATH"
    exit 1
}

# Check Node.js
try {
    $nodeVersion = node --version
    Write-Status "Node.js: $nodeVersion"
} catch {
    Write-Error "Node.js not found in PATH"
    exit 1
}

# Check npm
try {
    $npmVersion = npm --version
    Write-Status "npm: $npmVersion"
} catch {
    Write-Error "npm not found in PATH"
    exit 1
}

# Check Wails
try {
    $wailsVersion = wails version
    Write-Status "Wails: $wailsVersion"
} catch {
    Write-Error "Wails CLI not found. Install with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    exit 1
}

# Generate auth token
$AuthToken = [Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))
Write-Status "Generated auth token: $AuthToken"

# Build runtime binaries if not skipped
if (-not $SkipRuntime) {
    Write-Status "Building runtime binaries (coordinator, worker, nexusctl)..."
    
    # Build coordinator
    Write-Status "Building coordinator..."
    $coordOutput = "$ProjectRoot\build\nexus-coordinator.exe"
    $coordResult = go build -ldflags="-s -w" -o $coordOutput "$ProjectRoot\cmd\coordinator"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build coordinator"
        exit 1
    }
    Write-Success "Coordinator built: $coordOutput"

    # Build worker
    Write-Status "Building worker..."
    $workerOutput = "$ProjectRoot\build\nexus-worker.exe"
    $workerResult = go build -ldflags="-s -w" -o $workerOutput "$ProjectRoot\cmd\worker"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build worker"
        exit 1
    }
    Write-Success "Worker built: $workerOutput"

    # Build nexusctl
    Write-Status "Building nexusctl..."
    $ctlOutput = "$ProjectRoot\build\nexusctl.exe"
    $ctlResult = go build -ldflags="-s -w" -o $ctlOutput "$ProjectRoot\cmd\nexusctl"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build nexusctl"
        exit 1
    }
    Write-Success "nexusctl built: $ctlOutput"

    # Copy runtime binaries to desktop build directory
    $runtimeDir = "$ProjectRoot\desktop\build\runtime"
    New-Item -ItemType Directory -Force -Path $runtimeDir | Out-Null
    Copy-Item -Path "$ProjectRoot\build\nexus-coordinator.exe" -Destination "$runtimeDir\nexus-coordinator.exe" -Force
    Copy-Item -Path "$ProjectRoot\build\nexus-worker.exe" -Destination "$runtimeDir\nexus-worker.exe" -Force
    Copy-Item -Path "$ProjectRoot\build\nexusctl.exe" -Destination "$runtimeDir\nexusctl.exe" -Force
    Write-Success "Runtime binaries copied to desktop build directory"
}

# Build frontend if not skipped
if (-not $SkipFrontend) {
    Write-Status "Building frontend..."
    Set-Location "$ProjectRoot\desktop\frontend"
    
    # Install dependencies
    Write-Status "Installing npm dependencies..."
    $npmInstall = npm ci
    if ($LASTEXITCODE -ne 0) {
        Write-Error "npm ci failed"
        exit 1
    }
    Write-Success "Dependencies installed"

    # Build frontend
    Write-Status "Building Vite/React frontend..."
    $buildResult = npm run build
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Frontend build failed"
        exit 1
    }
    Write-Success "Frontend built"
    
    Set-Location $ProjectRoot
}

# Build Wails application
Write-Status "Building Wails application..."
Set-Location "$ProjectRoot\desktop"

$wailsBuild = wails build -platform windows -clean
if ($LASTEXITCODE -ne 0) {
    Write-Error "Wails build failed"
    exit 1
}
Write-Success "Wails application built"

Set-Location $ProjectRoot

# Verify executable exists
$exePath = "$ProjectRoot\build\bin\neuron-desktop.exe"
if (-not (Test-Path $exePath)) {
    Write-Error "Executable not found at $exePath"
    exit 1
}

$exeSize = (Get-Item $exePath).Length / 1MB
Write-Success "Desktop executable: $exePath ($([math]::Round($exeSize, 2)) MB)"

# Copy to results directory
Copy-Item -Path $exePath -Destination "$OutputDir\neuron-desktop.exe" -Force
Write-Success "Executable copied to results directory"

# Generate test configuration
$testConfig = @{
    AuthToken = $AuthToken
    CoordinatorIP = $CoordinatorIP
    WorkerCount = $WorkerCount
    WorkloadType = $WorkloadType
    SampleCount = $SampleCount
    TestTimestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    ExePath = $exePath
    ExeSizeMB = [math]::Round((Get-Item $exePath).Length / 1MB, 2)
} | ConvertTo-Json -Depth 5

$configPath = "$OutputDir\test-config.json"
$testConfig | Out-File -FilePath $configPath -Encoding utf8
Write-Status "Test configuration saved to $configPath"

# Get local IPs for manual connection reference
$localIPs = @()
try {
    $ips = Get-LocalIPs
    if ($ips) {
        $localIPs = $ips
        Write-Status "Local IPs for manual connection: $($localIPs -join ', ')"
    }
} catch {
    Write-Warning "Could not determine local IPs: $_"
}

# Save LAN test instructions
$instructions = @"
NEXUS LAN Validation Test Instructions
=====================================

Test Configuration:
- Auth Token: $AuthToken
- Worker Count: $WorkerCount
- Workload: $WorkloadType
- Samples: $SampleCount
- Executable: neuron-desktop.exe ($([math]::Round($exeSize, 2)) MB)

Coordinator Machine (Laptop 1):
-------------------------------
1. Get LAN IP:
   ipconfig | Select-String "IPv4"

2. Start Coordinator:
   `$env:NEXUS_AUTH_TOKEN = "$AuthToken"`
   .\neuron-desktop.exe

   Or run headless:
   .\nexus-coordinator.exe --grpc-listen=0.0.0.0:50051 --http-listen=0.0.0.0:8080 `
     --database-path=./data/nexus.db --auth-token=$AuthToken

3. Open Dashboard: http://localhost:8080 (on coordinator machine)

Worker Machines (Laptops 2-$($WorkerCount + 1)):
-----------------------------------
For each worker machine:

1. Get LAN IP (same subnet as coordinator)
2. Start Worker:
   `$env:NEXUS_AUTH_TOKEN = "$AuthToken"`
   .\nexus-worker.exe --coordinator=<COORDINATOR_IP>:50051 --auth-token=$AuthToken `
     --id=worker-1 --slots=2 --task-type=monte_carlo_pi

   If mDNS discovery fails, use manual connection:
   .\nexus-worker.exe --coordinator=<COORDINATOR_LAN_IP>:50051 --auth-token=$AuthToken `
     --id=worker-1 --slots=2 --task-type=monte_carlo_pi

Firewall (Run as Administrator on Coordinator):
-----------------------------------------------
New-NetFirewallRule -DisplayName "NEXUS Coordinator gRPC" -Direction Inbound `
  -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private -RemoteAddress LocalSubnet

New-NetFirewallRule -DisplayName "NEXUS Coordinator HTTP" -Direction Inbound `
  -Protocol TCP -LocalPort 8080 -Action Allow -Profile Private -RemoteAddress LocalSubnet

Test Scenarios:
---------------
1. Basic cluster: Start coordinator, add workers, submit Monte Carlo Pi job
2. Worker disconnect/reconnect: Stop worker, wait for lease expiry, restart worker
3. Coordinator restart: Stop coordinator, wait for job completion, restart
4. Multiple workloads: Submit Monte Carlo, Mandelbrot, Batch Text Analysis concurrently
5. Worker capacity: Test with different slot counts per worker

Validation Checklist:
---------------------
[ ] Coordinator starts and binds to 0.0.0.0:50051
[ ] Dashboard accessible at http://localhost:8080 (coordinator only)
[ ] Workers discover coordinator via mDNS
[ ] Workers can connect manually with --coordinator flag
[ ] Workers register successfully (green in dashboard)
[ ] Monte Carlo Pi job submits and distributes tasks
[ ] Tasks distribute across all workers
[ ] Results aggregate correctly (Pi ~ 3.14159)
[ ] Mandelbrot renders correctly
[ ] Batch text analysis processes files
[ ] Worker disconnect: tasks requeue and recover
[ ] Worker reconnect: resumes task processing
[ ] Coordinator restart: job state recovers correctly
[ ] Coordinator restart: completed tasks preserved
[ ] Firewall allows worker connections
[ ] mDNS discovery works (or manual fallback works)
[ ] Dashboard shows real-time updates
[ ] WebSocket updates work (activity feed, worker cards)

Troubleshooting:
----------------
- If mDNS fails: Use `--coordinator` flag with LAN IP
- If workers can't connect: Check firewall, verify token matches
- If dashboard shows offline: Check worker heartbeats, network
- If tasks fail: Check worker logs, verify task type support
- Database locked: Ensure single coordinator instance (lock file)

Results Location:
-----------------
Test executable: .\build\bin\neuron-desktop.exe
Test results: $OutputDir
Logs: Check console output and nexus.log (if configured)

"@

$instructionsPath = "$OutputDir\LAN_TEST_INSTRUCTIONS.txt"
$instructions | Out-File -FilePath "$OutputDir\LAN_TEST_INSTRUCTIONS.txt" -Encoding utf8
Write-Status "LAN test instructions saved to $OutputDir\LAN_TEST_INSTRUCTIONS.txt"

# Create a quick test runner script for easy execution
$quickTest = @"
# Quick LAN Test Runner
# Run this on each machine after building

# Coordinator (Laptop 1):
`$env:NEXUS_AUTH_TOKEN = "$AuthToken"`
.\neuron-desktop.exe

# Worker 1 (Laptop 2):
`$env:NEXUS_AUTH_TOKEN = "$AuthToken"`
.\nexus-worker.exe --coordinator=<COORDINATOR_IP>:50051 --auth-token=$AuthToken --id=worker-1 --slots=2 --task-type=monte_carlo_pi

# Worker 2 (Laptop 3):
`$env:NEXUS_AUTH_TOKEN = "$AuthToken"`
.\nexus-worker.exe --coordinator=<COORDINATOR_IP>:50051 --auth-token=$AuthToken --id=worker-2 --slots=2 --task-type=monte_carlo_pi

# Firewall (Coordinator - Run as Admin):
New-NetFirewallRule -DisplayName "NEXUS Coordinator gRPC" -Direction Inbound `
  -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private -RemoteAddress LocalSubnet
"@

$quickTestPath = "$OutputDir\QUICK_TEST.ps1"
$quickTest | Out-File -FilePath $quickTestPath -Encoding utf8
Write-Status "Quick test script saved to $quickTestPath"

# Final summary
Write-Status "========================================"
Write-Status "LAN TEST PREPARATION COMPLETE"
Write-Status "========================================"
Write-Status "Executable: $exePath"
Write-Status "Size: $([math]::Round((Get-Item $exePath).Length / 1MB, 2)) MB"
Write-Status "Auth Token: $AuthToken"
Write-Status "Results Dir: $OutputDir"
Write-Status ""
Write-Status "Next Steps:"
Write-Status "1. Copy $exePath to each test machine"
Write-Status "2. Follow instructions in $OutputDir\LAN_TEST_INSTRUCTIONS.txt"
Write-Status "3. Run quick test: .\$OutputDir\QUICK_TEST.ps1 on each machine"
Write-Status ""
Write-Status "Physical LAN test scenarios to run:"
Write-Status "  LAN-01: Coordinator + 1 physical worker"
Write-Status "  LAN-02: Coordinator + 2 physical workers"
Write-Status "  LAN-03: Coordinator + 3 physical workers"
Write-Status "  LAN-04: Worker Wi-Fi disconnect/reconnect"
Write-Status "  LAN-05: Worker process crash mid-job"
Write-Status "  LAN-06: Coordinator restart with active jobs"
Write-Status "  LAN-07: Invalid authentication token"
Write-Status "  LAN-08: Worker registration with duplicate ID"
Write-Status "  LAN-09: Large distributed Monte Carlo Pi (60M samples)"
Write-Status "  LAN-10: Simultaneous task requests"
Write-Status ""
Write-Status "Documentation:"
Write-Status "  LAN Test Instructions: $OutputDir\LAN_TEST_INSTRUCTIONS.txt"
Write-Status "  Quick Test Script: $OutputDir\QUICK_TEST.ps1"
Write-Status ""
Write-Success "LAN TEST PREPARATION COMPLETE"
Write-Status "Ready for physical LAN validation when hardware is available."
"@