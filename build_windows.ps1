$ErrorActionPreference = "Stop"

Push-Location $PSScriptRoot
try {
    go test ./...
    if ($LASTEXITCODE -ne 0) { throw "Tests failed." }
    # Native Win32 callbacks (LPARAM) and GlobalLock supply OS-owned addresses.
    # Their pointer conversions have explicit lifetime notes at the call sites.
    # Exclude only this analyzer; retain every other default go vet analyzer.
    go vet -unsafeptr=false ./...
    if ($LASTEXITCODE -ne 0) { throw "go vet failed." }

    New-Item -ItemType Directory -Force -Path dist | Out-Null
    go build -buildvcs=false -trimpath -ldflags "-H windowsgui -s -w" -o dist/Exeggscape.exe ./cmd/exeggscape
    if ($LASTEXITCODE -ne 0) { throw "GUI build failed." }
    go build -buildvcs=false -trimpath -ldflags "-s -w" -o dist/Exeggscape-cli.exe ./cmd/exeggscape-cli
    if ($LASTEXITCODE -ne 0) { throw "CLI build failed." }

    Get-FileHash -Algorithm SHA256 dist/Exeggscape.exe, dist/Exeggscape-cli.exe |
        Format-Table -AutoSize
    Write-Host "Built Exeggscape 1.0 in dist."
}
finally {
    Pop-Location
}
