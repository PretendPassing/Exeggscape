# Architecture

Exeggscape 1.0 uses a native Win32 frontend and a portable Go calculation engine. The 0.8.6 source is retained separately as a behaviour/data reference and is not a dependency of this source tree.

## Module boundaries

| Module | Responsibility |
|---|---|
| `internal/model` | LCRNG arithmetic, target PID verification, species data, localized names, measured game profiles and integer Safari catch/flee math |
| `internal/planner` | Complete raw-state windows, both-parity guard geometry, continuous routes, retail conversion, cancellation, progress and route recommendation |
| `internal/i18n` | Six interface catalogs; app language has no effect on game calculations |
| `internal/ui` | Native Windows controls, layout, application state, settings and clipboard interaction |
| `cmd/exeggscape` | Windows GUI entry point |
| `cmd/exeggscape-cli` | Portable command-line entry point for the same model and planner |

## Calculation flow

1. Validate the species, method, language profile, search bounds and target values.
2. Verify the accepted PID generated from the Encounter Seed and record the actual PID-roll count.
3. Derive species thresholds under the selected game profile.
4. Scan the orbit from the previous Encounter Seed, collecting maximal consecutive raw runs that pass the relevant predicates.
5. Fit guarded windows around compatible even before-A middle aims.
6. Connect Text, Bait and Ball aims with the documented extra-call ledger and phase constraints.
7. Convert complete routes into retail EonTimer intervals once and rank the valid candidates.

The core does not use interface labels, localized strings or display formatting to decide route validity. Both the GUI and CLI use the same planner.

## Coordinate contract

`Window.Start` and `Window.End` describe the natural passing **check-start** run. `Window.Aim` is the even upper-middle **before-A** raw index, relative to `Previous(EncounterSeed)`. `Window.Lag` maps that before-A coordinate to the relevant check. `GuardStart` and `GuardEnd` are before-A coordinates and include both exterior checks.

Widths are timing positions per parity. They are not raw-run length, phase duration or a human-hit probability. A normal battle frame advances two raw states; the four shake checks consume four consecutive raw RNG outputs.

The encounter clock supplies both the earliest legal input and the first returned interval. It includes the original retail −7 once, the fishing anchor when selected, and the lead/method correction. The CLI JSON includes this adjustment in `first_phase_adjustment`. Research injection coordinates never include that timer-only correction. The two later Bait + Rock intervals are differences of the before-A aims with their measured interstage extra calls removed.

## Search and recommendation

GUI searches always use a fixed horizon of 50,000,000 raw advances. It is not an editable or saved user preference. The calculation request retains a bound for developer CLI checks and automated tests. A candidate must pass all predicates and continuous timing checks before it can be ranked. Every route has an absolute floor of six guarded positions per parity in every phase. A large width in one phase cannot compensate for another phase below that floor.

All valid candidates use the score `120 × weakestWidth − totalAdvances / 59.6555`. One extra position in the limiting phase is valued at 120 seconds of waiting time. This is a documented ranking preference, not a human timing probability or a claim of an exhaustive universal optimum.

The first up to three result slots contain the top recommendations independently of the request's additional minimum. Remaining slots contain the highest-ranked routes meeting that minimum in every phase, deduplicated against the leading recommendations. With the default result count of five, that is up to three recommendations plus two filtered matches. A result count below three returns that many leading recommendations. The additional minimum defaults to six; raising it does not hide the first three routes or change their explicitly reported widths.

The recommendation describes the candidates found within the reported search scope. Dominated routes are removed: an equal-or-faster route with at least as much width in every phase supersedes a weaker candidate. A later Bait window can therefore replace a calibration recipe's phase partition without changing its final catch target or total wait. Route records retain their actual per-phase widths and total advances.

UI state must invalidate old results when calculation inputs change; background work must not apply stale results to a newer target. Output advances are hardware-independent. The GUI uses explicit `h`, `min` and `s` units with the standard 59.7275 frames/s time display; hardware-specific console mode belongs to EonTimer.

## Validation boundaries

Domain and planner tests establish mathematical properties and reference reconstruction. Cross-compilation establishes that a Windows executable can be produced. Neither is a claim of a Windows GUI runtime test or an additional retail capture. Runtime/build results belong in `verification`, and the final 1.0 acceptance gate is described in [Validation](docs/VALIDATION.md).

Native Win32 callback parameters and `GlobalLock` clipboard allocation return OS-owned addresses. Their conversion to Go views is documented at each call site, including the address lifetime. Windows vet runs exclude only the `unsafeptr` analyzer for these interop conversions and retain the other analyzers; unfiltered diagnostics are preserved in the verification report. Portable default vet remains a separate check.

## Research and implementation provenance

Pretend Passing supplied the requirements, emulator measurements, historical TAS evidence and retail acceptance tests, and directed the implementation. The Go implementation was produced with OpenAI Codex and ChatGPT under that direction. The visible application credit is **Researched by Pretend Passing**.
