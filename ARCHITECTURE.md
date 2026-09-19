# Architecture

Exeggscape is a Go application with a native Win32 interface.

## Components

- internal/core contains platform independent RNG calculation, encounter verification, catch math, route planning, formatting and tests.
- internal/ui contains the Win32 window, controls, layout, painting, clipboard handling and asynchronous searches.
- cmd/exeggscape contains the application entry point and crash log boundary.
- internal/ui/assets contains the Exeggcute badge artwork.

## Desktop behaviour

Advanced Options exposes Maximum advances, Minimum safe cluster and Number of results.

The Rules selector is visible only in Bait plus Rock mode. The Encounter selector is enabled only for species with more than one supported encounter method.

Each search captures its target, encounter method and rule model. Results from an older search are discarded when those inputs change.

## Timing implementation

The core stores raw route coordinates separately from user facing timer values. Encounter specific leads and real time corrections are applied only when values are formatted for the desktop interface.

The implemented RNG model and validation fixtures are documented in docs/RESEARCH.md.

## Build and test

Requires Go 1.23 or newer.

    go test ./...
    ./build_windows.ps1

The Windows build is written to dist/Exeggscape.exe.
