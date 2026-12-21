#!/usr/bin/env pwsh
<#
.SYNOPSIS
    Build script for NEURON Desktop application

.DESCRIPTION
    This script builds the NEURON desktop application including:
    - Coordinator binary
    - Worker binary
    - Desktop frontend (Wails v2)
    - Final desktop application bundle

.NOTES
    Requires: Go 1.23+, Node.js 18+, Wails v2 CLI, WebView2 runtime
#>

param(
    [string]$Configuration = "Release",
    [string]$OutputDir = "bin",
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

# Get script directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
$ProjectRoot = Split-Path -Parent $ScriptDir

Write-Status "Starting NEURON Desktop build..."
Write-Status "Project root: $ProjectRoot"

# Clean if requested
if ($Clean) {
    Write-Status "Cleaning previous builds..."
    Remove-Item -Path "$ProjectRoot\$OutputDir" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\frontend\node_modules" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\frontend\dist" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -Path "$ProjectRoot\desktop\build" -Recurse -Force -ErrorAction SilentlyContinue
}

# Create output directory
New-Item -ItemType Directory -Force -Path "$ProjectRoot\$OutputDir" | Out-Null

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

# Build runtime binaries (coordinator and worker)
if (-not $SkipRuntime) {
    Write-Status "Building runtime binaries..."
    
    # Build coordinator
    Write-Status "Building coordinator..."
    $coordOutput = "$ProjectRoot\$OutputDir\neuron-coordinator.exe"
    $coordResult = go build -ldflags="-s -w" -o $coordOutput "$ProjectRoot\cmd\coordinator"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build coordinator"
        exit 1
    }
    Write-Success "Coordinator built: $coordOutput"

    # Build worker
    Write-Status "Building worker..."
    $workerOutput = "$ProjectRoot\$OutputDir\neuron-worker.exe"
    $workerResult = go build -ldflags="-s -w" -o $workerOutput "$ProjectRoot\cmd\worker"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build worker"
        exit 1
    }
    Write-Success "Worker built: $workerOutput"

    # Build nexusctl
    Write-Status "Building neuronctl..."
    $ctlOutput = "$ProjectRoot\$OutputDir\neuronctl.exe"
    $ctlResult = go build -ldflags="-s -w" -o $ctlOutput "$ProjectRoot\cmd\neuronctl"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to build neuronctl"
        exit 1
    }
    Write-Success "neuronctl built: $ctlOutput"

    # Copy runtime binaries to desktop build directory
    $runtimeDir = "$ProjectRoot\desktop\build\runtime"
    New-Item -ItemType Directory -Force -Path $runtimeDir | Out-Null
    Copy-Item -Path "$ProjectRoot\$OutputDir\neuron-coordinator.exe" -Destination "$runtimeDir\neuron-coordinator.exe" -Force
    Copy-Item -Path "$ProjectRoot\$OutputDir\neuron-worker.exe" -Destination "$runtimeDir\neuron-worker.exe" -Force
    Copy-Item -Path "$ProjectRoot\$OutputDir\neuronctl.exe" -Destination "$runtimeDir\neuronctl.exe" -Force
    Write-Success "Runtime binaries copied to desktop build directory"
}

# Build frontend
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
Set-Location "$ProjectRoot"

$wailsBuild = wails build -platform windows -clean -o "$ProjectRoot\desktop\build\bin"
if ($LASTEXITCODE -ne 0) {
    Write-Error "Wails build failed"
    exit 1
}
Write-Success "Wails application built"

# Copy final executable to output directory
$finalExe = "$ProjectRoot\desktop\build\bin\neuron-desktop.exe"
if (Test-Path $finalExe) {
    Copy-Item -Path $finalExe -Destination "$ProjectRoot\$OutputDir\neuron-desktop.exe" -Force
    Write-Success "Desktop executable copied to output: $ProjectRoot\$OutputDir\neuron-desktop.exe"
} else {
    Write-Error "Wails build output not found at $finalExe"
    exit 1
}

# Generate checksums
Write-Status "Generating checksums..."
$files = Get-ChildItem "$ProjectRoot\$OutputDir" -Filter "*.exe"
foreach ($file in $files) {
    $sha256 = Get-FileHash -Path $file.FullName -Algorithm SHA256
    Write-Host "  $($file.Name): $($sha256.Hash)"
}

# Create release info
$releaseInfo = @{
    version = "0.13.0"
    buildTime = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    goVersion = (go version).ToString()
    nodeVersion = node --version
    wailsVersion = wails version
    files = @()
}

foreach ($file in $files) {
    $sha256 = Get-FileHash -Path $file.FullName -Algorithm SHA256
    $releaseInfo.files += @{
        name = $file.Name
        size = $file.Length
        sha256 = $sha256.Hash
    }
}

$releaseJson = $releaseInfo | ConvertTo-Json -Depth 5
$releaseJson | Out-File -FilePath "$ProjectRoot\$OutputDir\release-info.json" -Encoding utf8
Write-Success "Release info saved to $ProjectRoot\$OutputDir\release-info.json"

Write-Success "NEURON Desktop build completed successfully!"
Write-Status "Output directory: $ProjectRoot\$OutputDir"
Write-Status "Files:"
Get-ChildItem "$ProjectRoot\$OutputDir" | ForEach-Object {
    Write-Host "  $($_.Name) - $([math]::Round($_.Length / 1MB, 2)) MB"
}