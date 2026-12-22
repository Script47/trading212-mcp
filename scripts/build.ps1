param (
    [string]$Version = "dev"
)

$ErrorActionPreference = "Stop"

# Resolve paths relative to this script
$ScriptDir = $PSScriptRoot
$ProjectDir = Split-Path $ScriptDir -Parent
$OutputDir = Join-Path $ProjectDir "dist"

# Create output directory
New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null

# Build
Push-Location $ProjectDir
try {
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "1"

    go build -trimpath -ldflags="-s -w -X main.version=$Version" `
        -o (Join-Path $OutputDir "trading212-mcp.exe") .

    if ($LASTEXITCODE -ne 0) {
        throw "Go build failed"
    }
}
finally {
    Pop-Location
}

Write-Host "Build complete: $OutputDir\trading212-mcp.exe"
