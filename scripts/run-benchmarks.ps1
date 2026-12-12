<#
.SYNOPSIS
    Run NEXUS benchmark suite

.DESCRIPTION
    Executes all benchmark tests for the NEXUS distributed computing platform.
    Generates performance baselines and comparison reports.

.PARAMETER Iterations
    Number of iterations for each benchmark (default: auto)

.PARAMETER OutputDir
    Directory to write benchmark results (default: ./benchmarks)

.PARAMETER Benchmarks
    Comma-separated list of benchmarks to run (default: all)

.PARAMETER CPUs
    Number of CPUs to use (default: all)

.EXAMPLE
    .\scripts\run-benchmarks.ps1

.EXAMPLE
    .\scripts\run-benchmarks.ps1 -Iterations 10 -OutputDir ./benchmarks/run1

.EXAMPLE
    .\scripts\run-benchmarks.ps1 -Benchmarks "BenchmarkJobCreation,BenchmarkTaskLease"
#>

param(
    [int]$Iterations = 0,
    [string]$OutputDir = ".\benchmarks",
    [string]$Benchmarks = "",
    [int]$CPUs = 0
)

$ErrorActionPreference = "Stop"

# Create output directory
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$resultsFile = Join-Path $OutputDir "benchmark-results-$timestamp.txt"
$summaryFile = Join-Path $OutputDir "benchmark-summary-$timestamp.txt"

Write-Host "=== NEXUS Benchmark Suite ===" -ForegroundColor Cyan
Write-Host "Timestamp: $timestamp"
Write-Host "Output: $resultsFile"
Write-Host ""

# Build the project first
Write-Host "Building project..." -ForegroundColor Yellow
.\scripts\build.ps1
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}
Write-Host "Build successful" -ForegroundColor Green
Write-Host ""

# Determine benchmark flags
$benchFlags = "-v"
if ($Iterations -gt 0) {
    $benchFlags += " -benchtime=${Iterations}x"
}
if ($CPUs -gt 0) {
    $benchFlags += " -cpu=$CPUs"
}
if ($Benchmarks) {
    $benchFlags += " -run=$Benchmarks"
}

# Run coordinator benchmarks
Write-Host "Running coordinator benchmarks..." -ForegroundColor Yellow
$coordArgs = "test", "-bench=^Benchmark", "-benchmem", "-count=1", "./tests/benchmarks/coordinator_bench_test.go", "./tests/benchmarks/coordinator_bench_test.go"
# Fix: run from tests/benchmarks directory
$coordResult = go test -bench=. -benchmem -count=1 ./tests/benchmarks/... 2>&1 | Tee-Object -Variable coordOutput
Write-Host $coordResult

# Save coordinator results
$coordOutput | Out-File -FilePath $resultsFile -Encoding utf8

# Run worker benchmarks
Write-Host ""
Write-Host "Running worker benchmarks..." -ForegroundColor Yellow
$workerResult = go test -bench=. -benchmem -count=1 ./tests/benchmarks/... -run=Worker 2>&1 | Tee-Object -Variable workerOutput
Write-Host $workerResult
$workerOutput | Out-File -FilePath $resultsFile -Encoding utf8 -Append

# Run integration benchmarks
Write-Host ""
Write-Host "Running integration benchmarks..." -ForegroundColor Yellow
$intResult = go test -bench=. -benchmem -count=1 ./tests/benchmarks/... -run=Integration 2>&1 | Tee-Object -Variable intOutput
Write-Host $intResult
$intOutput | Out-File -FilePath $resultsFile -Encoding utf8 -Append

# Generate summary
Write-Host ""
Write-Host "Generating summary..." -ForegroundColor Yellow

$summary = @"
NEXUS Benchmark Summary
=======================
Date: $(Get-Date -Format "yyyy-MM-dd HH:mm:ss")
Go Version: $(go version)
CPU Cores: $([System.Environment]::ProcessorCount)
OS: $([System.Environment]::OSVersion.Version)

"@

# Parse benchmark results for summary
$benchResults = Get-Content $resultsFile
$summary += "KEY RESULTS:`n"
$summary += "------------`n"

foreach ($line in $benchResults) {
    if ($line -match '^Benchmark\w+\s+\d+\s+[\d.]+\s+(ns|µs|ms|s)/op') {
        $summary += "$line`n"
    }
}

$summary | Out-File -FilePath $summaryFile -Encoding utf8
Write-Host "Summary saved to: $summaryFile" -ForegroundColor Green

# Show key results
Write-Host ""
Write-Host "=== KEY BENCHMARK RESULTS ===" -ForegroundColor Cyan
$benchResults | Where-Object { $_ -match '^Benchmark\w+\s+\d+\s+[\d.]+\s+(ns|µs|ms|s)/op' } | ForEach-Object { Write-Host $_ }

Write-Host ""
Write-Host "=== BENCHMARK COMPLETE ===" -ForegroundColor Cyan
Write-Host "Full results: $resultsFile"
Write-Host "Summary: $summaryFile"