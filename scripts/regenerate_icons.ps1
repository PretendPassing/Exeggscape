$ErrorActionPreference = "Stop"

Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    # Package the existing badge; preserve the source PNG verbatim in the ICO.
    go run ./scripts/make_icon.go
    if ($LASTEXITCODE -ne 0) { throw "Icon packaging failed." }

    # This pinned development-only tool writes a Windows x64 COFF resource.
    # Normal application builds use the bundled .syso and require no tool.
    go run github.com/akavel/rsrc@v0.10.2 -arch amd64 `
        -ico internal/ui/assets/exeggscape.ico `
        -o cmd/exeggscape/rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw "Icon resource generation failed." }
}
finally {
    Pop-Location
}
