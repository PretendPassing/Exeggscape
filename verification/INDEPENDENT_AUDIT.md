# Independent regression audit

This audit supplements the implementation's own tests. It does not represent
new emulator measurements or new retail tests of the rewritten application.

## Reference provenance

The input is the research record through 2026-11-21, including all six
user-confirmed dummy Chansey Bait + Rock retail captures. The tested editions
were German, Japanese and French FireRed, and English, Spanish and Italian
LeafGreen. Other language/edition combinations and every revision are not
independently established by these captures.

The original 42-file source reference was hashed before the clean rewrite.
Run `python3 verification/verify_baseline.py /path/to/original/source` to check
that it remains unchanged. The new application is in a separate directory.

## Independent checks

`internal/planner/fixture_regression_test.go` contains fixed reference values,
not values obtained by calling the new search algorithm:

- All six exact dummy Chansey retail recipes and their middle indices.
- Historical Nidorino, Parasect and Dragonair profile-transfer calculations.
- A second Chansey fixture with a real 16-position Bait window, protecting
  against artificial truncation to the requested minimum.
- An independent 64-bit multiply/mask LCG orbit. It does not reuse the
  implementation's `Next` or `Advance` to decide reference-state safety.
- Every protected raw state, including both exterior guards. Ball checks
  consume four consecutive raw draws, with strict `< threshold` comparison.
- For each of the six retail recipes, all 686 combinations of two lanes and
  three absolute beep errors from -3 to +3. The simulation uses the measured
  interstage extras of 6 and 14 raw calls.
- Rejection of a one-frame wrong phase even when the sum is adjusted.
- Rejection of an otherwise safe middle whose advertised window edge fails.
- Exact pair geometry, including the case where an even upper middle cannot
  be placed in a run that is long enough only on the wrong parity.
- Game-language Ball-only compensation and the fishing lead conversion.
- End-to-end searches for every retail language within 125,000 raw advances.
  Every returned protected state is checked again using the independent orbit.

`independent_search_acceptance.json` records those search results. The planner
can choose a wider Bait window at the same total time, so its suggested phase
distribution can differ from the particular retail-tested recipe. The exact
tested recipes remain separate conversion and safety regressions. A newly
selected distribution is not itself labelled as a new completed retail test.

The latest explicitly requested selection policy is also tested: the first
up-to-three recommended routes use the absolute floor of six independently of
the chosen minimum. Additional rows must satisfy that chosen minimum in every
phase. A high-minimum-30 regression ensures the recommendations remain visible
while extra rows respect the stricter filter. The six interface translations
label the field as the minimum for additional routes.

## Ball-only conversion rationale

For the historical German calibration, an even before-A Ball middle `R` has
its first effective check at `C = R + 77`. Substituting this into the retained
Sweet Scent timer conversion yields `R/2 + 288 - PID rolls`, with the first
retail -7 already included.

The language profile first converts an effective check target back to its own
before-A `R`. Reusing a timer based only on `C` would silently discard the
language-specific Ball offset. The new conversion keeps that compensation.
This transfer is a calculated reference, not a claim that non-German
Ball-only routes have already passed the user's planned retail acceptance.

## Navigation floor clarification

The established planning floors apply to nominal phase intervals. During
review, an additional constraint requiring those same floors at every
independent edge was identified as a new, unmeasured restriction. It rejected
recorded Parasect transfer examples despite correct seeds and conversions.
That extra restriction was removed; the measured call ledger, even middle
alignment and protected-state predicates remain enforced.

## Verification log

`independent_fixture_tests.txt` records the model/planner fixture suite with
the race detector. `independent_all_package_tests.txt` records a subsequent
race-detector run across all packages, including UI layout, settings and
presentation tests. Both runs passed.

## GUI source review

The independent code review checked the Win64 native structure layout,
Unicode clipboard ownership, UI-thread result handoff, cancellation, stale
result invalidation and separation of app language from game language.

The worker passes only a token through `PostMessage`; shared completion and
progress maps are protected by a mutex. Mathematical input changes cancel the
old request, clear its selected route and disable copy actions. App-language
and hardware-display changes preserve the computed route, as intended.

Review findings were addressed by the GUI owner: initial DPI-aware work-area
sizing, negative/list-suppression notification guards, compact layout and
vertical scrolling for short high-DPI screens, scrollbar-width allowance,
keyboard focus visibility, and honest scanned-range status. The recommendation
policy and its search scope are available in the localized help text.

This source review and the platform-neutral tests are not a claim of a native
Windows runtime test. Cross-build and any Windows/Wine smoke tests are recorded
separately in the release verification results.

## Subsequent real-Windows repaint report

The user's Preview 2 screenshots showed persistent white borders and list/text
fragments after changing the advanced layout. Their x positions correlate with
the right edges of the Mode and Method combobox hosts. This was a genuine
runtime defect despite the earlier platform-neutral layout tests.

The corrective source review covers deterministic child positioning with
`NOREDRAW` and `NOCOPYBITS`, sibling clipping, opaque/actual background erasure,
and complete descendant redraw after the final layout. The closed combobox
host's actual rectangle is measured; if it remains taller than the visible
field, only that host is clipped to its DPI-scaled field rectangle. Its
separate dropdown popup is untouched.

Region ownership was checked explicitly: Windows owns a successfully assigned
region; only a failed assignment deletes the new region locally. Clearing the
host region passes a null region rather than deleting an OS-owned handle.
The source correction still requires the user's real-Windows visual retest;
this audit does not declare the observed defect fixed merely from compilation.

## Preview 4 icon and table polish

The badge remains byte-for-byte identical to the original PNG. The ICO contains
nine valid PNG images: the original 57×58 image and square 16, 20, 24, 32, 40,
48, 64 and 128 pixel variants. The resource group has ID 1, matching the native
loader; all nine RT_ICON payloads match the ICO frames. The independent
`verify_icon_resources.py` tool can check both the COFF input and a linked PE.

Review identified that `LoadImageW` with `LR_SHARED` does not guarantee separate
sizes for one resource name. The implementation now uses nonshared loads and
an owned cache keyed by module, width and height. Window destruction precedes
class unregistration and owned icon destruction; if unregistration fails,
icons are retained until process exit rather than freed while still in use.
Both large and small class/window icons are assigned, DPI changes refresh the
window icons, and icon-load failure uses a nonfatal standard-icon fallback.

The ListView extended style changes from `0x10021` to `0x10020`: gridlines are
removed while full-row selection and double buffering remain enabled. The
previous layout/repaint corrections remain in place.

All model/planner Go files, including timing, regional rules and route
selection, match the before-polish SHA-256 snapshot in
`preview4_math_scope_before.json`. No new native visual execution is claimed by
this source/resource audit.


## Preview2 correction

The unrequested hardware selector and setting were removed from GUI and CLI. Console configuration belongs only to EonTimer. Fifteen calculation/model/planner files are hash-identical to Preview1; copied Advances and measured offsets are unchanged. Final94tests and race checks pass; current results are in BUILD_REPORT.json and final_* logs. Earlier independent logs describe the prior preview.
