#!/usr/bin/env pwsh
<#
.SYNOPSIS
    Reliable Wails build diagnostic script for NEXUS
.DESCRIPTION
    Executes Wails builds with proper process tracking, logging, and timeout handling.
    Avoids OpenCode shell issues by using direct PowerShell execution.
#>

param(
    [string]$ProjectRoot = "D:\Projects\nexus",
    [string]$Platform = "windows",
    [switch]$Clean,
    [switch]$SkipBindings,
    [switch]$Verbose,
    [int]$TimeoutSeconds = 600
)

$ErrorActionPreference = "Stop"

function Write-Log {
    param([string]$Message, [string]$Level = "INFO")
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss.fff"
    Write-Host "[$timestamp] [$Level] $Message"
}

function Start-Build {
    param(
        [string]$ProjectRoot,
        [string]$Platform,
        [bool]$Clean,
        [bool]$SkipBindings,
        [bool]$Verbose,
        [int]$TimeoutSeconds
    )

    $buildArgs = @("build", "-platform", $Platform)
    if ($Clean) { $buildArgs += "-clean" }
    if ($SkipBindings) { $buildArgs += "-skipbindings" }
    if ($Verbose) { $buildArgs += "-v", "2" }

    Write-Log "Starting Wails build with args: $($buildArgs -join ' ')"
    Write-Log "Working directory: $ProjectRoot"
    Write-Log "Timeout: ${TimeoutSeconds}s"

    $startTime = Get-Date
    $process = Start-Process -FilePath "wails" -ArgumentList $buildArgs -WorkingDirectory $ProjectRoot `
        -NoNewWindow -PassThru -RedirectStandardOutput "$ProjectRoot\build\wails-build-stdout.log" `
        -RedirectStandardError "$ProjectRoot\wails-build-stderr.log"

    if (-not $process) {
        Write-Log "Failed to start wails process" "ERROR"
        return $null
    }

    Write-Log "Started process PID: $($process.Id)"
    
    try {
        $completed = $process.WaitForExit($TimeoutSeconds * 1000)
        $duration = (Get-Date) - $startTime
        
        if ($completed) {
            Write-Log "Build completed in $($duration.TotalSeconds.ToString('F1'))s with exit code: $($process.ExitCode)"
            return $process.ExitCode
        } else {
            Write-Log "Build timed out after ${TimeoutSeconds}s - killing process tree" "WARN"
            Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
            $childProcs = Get-CimInstance Win32_Process -Filter "ParentProcessId = $($process.Id)" -ErrorAction SilentlyContinue
            foreach ($child in $childProcs) {
                Stop-Process -Id $child.ProcessId -Force -ErrorAction SilentlyContinue
            }
            return $null
        }
    } catch {
        Write-Log "Build error: $_" "ERROR"
        return $null
    }
}

# Ensure build directory exists
if (-not (Test-Path "$ProjectRoot\build")) {
    New-Item -ItemType Directory -Path "$ProjectRoot\build" -Force | Out-Null
}

# Record environment info
Write-Log "=== Environment Information ==="
Write-Log "Wails version: $(wails version)"
Write-Log "Go version: $(go version)"
Write-Log "Node version: $(node --version)"
Write-Log "npm version: $(npm --version)"
Write-Log ""

# Run the build
$exitCode = Start-Build -ProjectRoot $ProjectRoot -Platform $Platform -Clean $Clean -SkipBindings $SkipBindings -Verbose $Verbose -TimeoutSeconds $TimeoutSeconds

if ($exitCode -eq $null) {
    Write-Log "BUILD FAILED OR TIMED OUT" "ERROR"
    exit 1
} elseif ($exitCode -eq 0) {
    Write-Log "BUILD SUCCEEDED" "SUCCESS"
    exit 0
} else {
    Write-Log "BUILD FAILED with exit code: $exitCode" "ERROR"
    exit $exitCode
}