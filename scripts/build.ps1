<#
.SYNOPSIS
    Build script for NEXUS distributed computing platform.
.DESCRIPTION
    Compiles the coordinator, worker, and nexusctl executables.
    Generates gRPC code from Protocol Buffers definitions.
.NOTES
    Requires: Go 1.23+, protoc, protoc-gen-go, protoc-gen-go-grpc
#>

param(
    [switch]$Clean,
    [switch]$SkipProto,
    [string]$OutputDir = "bin"
)

$ErrorActionPreference = "Stop"

Write-Host "=== NEXUS Build Script ===" -ForegroundColor Cyan

# Ensure we're in the project root
$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition | Split-Path -Parent
Set-Location $ProjectRoot

# Clean previous builds
if ($Clean) {
    Write-Host "Cleaning previous builds..." -ForegroundColor Yellow
    if (Test-Path $OutputDir) {
        Remove-Item -Recurse -Force $OutputDir
    }
    if (Test-Path "api\neuron\v1\cluster.pb.go") {
        Remove-Item "api\neuron\v1\cluster.pb.go"
    }
    if (Test-Path "api\neuron\v1\cluster_grpc.pb.go") {
        Remove-Item "api\neuron\v1\cluster_grpc.pb.go"
    }
    if (Test-Path "api\neuron\v1\workload.pb.go") {
        Remove-Item "api\neuron\v1\workload.pb.go"
    }
    if (Test-Path "api\neuron\v1\workload_grpc.pb.go") {
        Remove-Item "api\neuron\v1\workload_grpc.pb.go"
    }
}

# Create output directory
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

# Generate gRPC code from Protocol Buffers
if (-not $SkipProto) {
    $protoFiles = @("api\neuron\v1\cluster.proto", "api\neuron\v1\workload.proto")
    $goOut = "api\neuron\v1"

    # Check if protoc is available
    $protocPath = Get-Command protoc -ErrorAction SilentlyContinue
    if (-not $protocPath) {
        Write-Host "protoc not found; using committed generated code (pass -SkipProto to silence)." -ForegroundColor Yellow
    } else {
        Write-Host "Generating gRPC code from Protocol Buffers..." -ForegroundColor Yellow

        # Check if Go plugins are available
        $protocGenGo = Get-Command protoc-gen-go -ErrorAction SilentlyContinue
        $protocGenGoGrpc = Get-Command protoc-gen-go-grpc -ErrorAction SilentlyContinue

        if (-not $protocGenGo -or -not $protocGenGoGrpc) {
            Write-Host "Installing Go protoc plugins..." -ForegroundColor Yellow
            go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
            go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
            # Refresh PATH
            $env:PATH = [System.Environment]::GetEnvironmentVariable("PATH","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("PATH","User")
            $protocGenGo = Get-Command protoc-gen-go -ErrorAction SilentlyContinue
            $protocGenGoGrpc = Get-Command protoc-gen-go-grpc -ErrorAction SilentlyContinue

            if (-not $protocGenGo -or -not $protocGenGoGrpc) {
                Write-Error "Failed to install protoc Go plugins. Ensure Go bin directory is in PATH."
                exit 1
            }
        }

        # Generate code for each proto file
        foreach ($protoFile in $protoFiles) {
            & protoc `
                --proto_path=api `
                --go_out=$goOut --go_opt=paths=source_relative `
                --go-grpc_out=$goOut --go-grpc_opt=paths=source_relative `
                $protoFile

            if ($LASTEXITCODE -ne 0) {
                Write-Error "Protocol Buffer code generation failed for $protoFile."
                exit 1
            }
        }

        Write-Host "gRPC code generated successfully." -ForegroundColor Green
    }
}

# Download Go dependencies
Write-Host "Downloading Go dependencies..." -ForegroundColor Yellow
go mod tidy
go mod download

# Download frontend dependencies (HTMX, Alpine.js already downloaded)
Write-Host "Verifying frontend assets..." -ForegroundColor Yellow
if (-not (Test-Path "web\static\js\htmx.min.js")) {
    Write-Host "Downloading HTMX..." -ForegroundColor Yellow
    Invoke-WebRequest -Uri "https://unpkg.com/htmx.org@1.9.12/dist/htmx.min.js" -OutFile "web\static\js\htmx.min.js"
}
if (-not (Test-Path "web\static\js\alpine.min.js")) {
    Write-Host "Downloading Alpine.js..." -ForegroundColor Yellow
    Invoke-WebRequest -Uri "https://cdn.jsdelivr.net/npm/alpinejs@3.13.5/dist/cdn.min.js" -OutFile "web\static\js\alpine.min.js"
}

# Copy web assets to cmd/coordinator for embedding
Write-Host "Copying web assets for embedding..." -ForegroundColor Yellow
$webSrc = "web"
$webDst = "cmd\coordinator\web"
if (Test-Path $webDst) {
    Remove-Item -Recurse -Force $webDst
}
Copy-Item -Path $webSrc -Destination $webDst -Recurse -Force
Write-Host "Web assets copied to cmd\coordinator\web" -ForegroundColor Green

# Build coordinator
Write-Host "Building coordinator..." -ForegroundColor Yellow
go build -o "$OutputDir\NEURON-coordinator.exe" ./cmd/coordinator
if ($LASTEXITCODE -ne 0) {
    Write-Error "Coordinator build failed."
    exit 1
}

# Build worker
Write-Host "Building worker..." -ForegroundColor Yellow
go build -o "$OutputDir\NEURON-worker.exe" ./cmd/worker
if ($LASTEXITCODE -ne 0) {
    Write-Error "Worker build failed."
    exit 1
}

# Build NEURONctl
Write-Host "Building NEURONctl..." -ForegroundColor Yellow
go build -o "$OutputDir\NEURONctl.exe" ./cmd/nexusctl
if ($LASTEXITCODE -ne 0) {
    Write-Error "NEURONctl build failed."
    exit 1
}

Write-Host "`n=== Build Complete ===" -ForegroundColor Cyan
Write-Host "Binaries created in ${OutputDir}:" -ForegroundColor Green
Get-ChildItem $OutputDir | ForEach-Object { Write-Host "  $($_.Name)" }