<#
.SYNOPSIS
    Start a NEXUS Worker.
.DESCRIPTION
    Launches a worker that connects to the coordinator.
    Authentication token must be provided via --auth-token parameter or NEXUS_AUTH_TOKEN environment variable.
    Supported task types must match registered handlers on the worker.
#>

param(
    [string]$WorkerId = "worker-1",
    [string]$CoordinatorAddress = "192.168.1.10:50051",
    [string]$AuthToken = "",
    [int]$MaxConcurrentTasks = 2,
    [int]$HeartbeatInterval = 5,
    [int]$ReconnectInitialDelay = 1,
    [int]$ReconnectMaxDelay = 30,
    [double]$ReconnectMultiplier = 2.0,
    [string[]]$SupportedTaskTypes = @("monte_carlo_pi")
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition | Split-Path -Parent
Set-Location $ProjectRoot

$ExePath = "bin\nexus-worker.exe"
if (-not (Test-Path $ExePath)) {
    Write-Error "Worker executable not found at $ExePath. Run .\scripts\build.ps1 first."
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

# Validate supported task types
if ($SupportedTaskTypes.Count -eq 0) {
    Write-Error "At least one supported task type must be specified."
    exit 1
}

# Build arguments
$Args = @()
$Args += "--id=$WorkerId"
$Args += "--coordinator=$CoordinatorAddress"
$Args += "--auth-token=$AuthToken"
$Args += "--slots=$MaxConcurrentTasks"
$Args += "--heartbeat-interval=$HeartbeatInterval"
$Args += "--reconnect-initial-delay=$ReconnectInitialDelay"
$Args += "--reconnect-max-delay=$ReconnectMaxDelay"
$Args += "--reconnect-multiplier=$ReconnectMultiplier"

# Pass supported task types as a single comma-separated argument
$TaskTypeArgument = $SupportedTaskTypes -join ","
$Args += "--task-type=$TaskTypeArgument"

Write-Host "Starting NEXUS Worker..." -ForegroundColor Cyan
Write-Host "Worker ID: $WorkerId" -ForegroundColor Gray
Write-Host "Coordinator: $CoordinatorAddress" -ForegroundColor Gray
Write-Host "Slots: $MaxConcurrentTasks" -ForegroundColor Gray
Write-Host "Task Types: $TaskTypeArgument" -ForegroundColor Gray
Write-Host ""

& $ExePath @Args