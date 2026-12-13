# Build Exeggscape 1.0

The project uses the Go standard library and has no third-party Go module dependencies. Install Go 1.23 or newer.

From the source directory on Windows, run this command in PowerShell.

```powershell
.\build_windows.ps1
```

This runs the package tests and `go vet -unsafeptr=false`, then builds the native Windows application and a separate command-line planner in `dist`. The bundled Windows resource supplies the executable icon automatically. The normal build needs no separate icon compiler. Only the native-pointer analyzer is excluded for the documented Win32 callback and clipboard address conversions. The other analyzers remain enabled. The full diagnostics are retained with the verification reports.

Run these commands to test the portable code and build the command-line planner.

```sh
go test ./...
go vet ./...
go build ./cmd/exeggscape-cli
```

The GUI is Windows-only. The command-line planner and calculation tests are portable. The [Architecture](ARCHITECTURE.md) describes the modules and their boundaries.

## Command-line planner

The CLI uses the same calculation engine and recommendation ranking as the GUI. For example, show the Italian dummy Chansey recommendations followed by additional matches with a minimum of seven frames.

```sh
go run ./cmd/exeggscape-cli -species 113 -seed 1BBD67B1 -pid 6ECAE9F8 -game it -mode bait-rock -method sweet-scent -min 7 -results 5 -format text
```

Set `-lead higher` or `-lead same-or-lower`. The default is higher. Use `-format json` for structured output and `-progress` to send progress to standard error. `-min` sets the minimum for matches after the first three recommendations. It defaults to six. `-results` sets the total number of displayed routes. The developer/test CLI additionally supports `-end` to override the horizon for bounded checks and `-timeout 30s` to set a deadline. These are not GUI settings. `-h` lists all options.

Windows may show a reputation warning for an unsigned executable. The download includes the source and build instructions.
