$ErrorActionPreference = "Stop"

Push-Location $PSScriptRoot
try {
    go test ./...
    New-Item -ItemType Directory -Force -Path dist | Out-Null
    go build -buildvcs=false -trimpath -ldflags "-H windowsgui -s -w" -o dist/Exeggscape.exe ./cmd/exeggscape
    Write-Host "Built: dist/Exeggscape.exe"
}
finally {
    Pop-Location
}
