# Research and calculation contract

These notes describe the measured model used by the rewrite. The authoritative research record was maintained separately throughout the emulator and retail tests. Older withdrawn hypotheses are not new calibration inputs.

## LCRNG

The orbit is the Generation III 32-bit LCRNG:

```text
next(s) = (0x41C64E6D × s + 0x6073) mod 2^32
previous(s) = ((s − 0x6073) × 0xEEB9EB65) mod 2^32
```

All route raw coordinates below use `Previous(EncounterSeed)` as index zero. A normal steady battle frame advances two raw calls. This does not make the four catch draws stride two: those draws are consecutive raw outputs.

The encounter generator consumes slot, level and nature calls, then nature-matched PID attempts. The known generation count after the Encounter Seed is `5 + 2 × PIDRolls`. The accepted PID must match the supplied PID.

## Measured game profiles

| Language | Text raw lag | Bait raw lag | Ball raw lag | Ball offset | Retail edition used |
|---|---:|---:|---:|---:|---|
| German | 76 | 767 | 77 | +37F | FireRed |
| English | 76 | 763 | 69 | +33F | LeafGreen |
| Japanese | 74 | 721 | 63 | +30F | FireRed 1.0 |
| Spanish | 76 | 771 | 69 | +33F | LeafGreen |
| French | 76 | 753 | 75 | +36F | FireRed |
| Italian | 76 | 743 | 69 | +33F | LeafGreen |

These lags map a before-A coordinate to the operational check coordinate. Text's late block ends at 76 raw in the five international profiles and 74 in Japanese. The measured Text discontinuities are at frames 30/35 internationally and 29/34 in Japanese.

Spanish Bait raw distances are exact, while the blind-prefix native-frame count was ambiguous. Its directly measured endpoint is 771 raw; the model does not silently replace that observation with an assumed native-frame count.

The Ball offsets are operational mappings supported by the measured batches and the corresponding injection/retail route. They are not a claim that every individual check was isolated with a program-counter breakpoint in every language.

## Safari thresholds

Let `c` be the species catch rate and `f` its flee rate. Integer divisions below round down.

- Base catch factor: `c × 100 / 1275`.
- After Bait: `max(3, baseCatchFactor / 2)`.
- After Rock: `min(20, baitCatchFactor × 2)`.
- Base escape factor: `max(2, f × 100 / 1275)`.
- International eating escape factor: `max(1, baseEscapeFactor / 4)`.
- Japanese Bait/Rock behaviour retains the base escape factor.

The flee threshold is five times the relevant escape factor. A stay check passes when `High16(state) % 100 >= fleeThreshold`, including equality.

For the catch factor, the integer catch calculation is:

```text
effectiveRate = factor × 1275 / 100
odds = (effectiveRate × 15 / 10) / 3
threshold = 1048560 / isqrt(isqrt(16711680 / odds))
```

A Ball succeeds only if each of four consecutive `High16` values is strictly below the threshold. Equality fails.

For Chansey, the unmodified, Bait-only and Bait + Rock thresholds are **30840**, **34952** and **41942**. The first flee threshold is **45**. After Bait, it is **10** internationally and **45** in Japanese. Other species use their own rates.

## Complete paired windows

A natural run is a maximal consecutive raw interval of passing check starts. A width `K` requires `2K` core starts and two additional exterior guard starts.

With even upper-middle before-A aim `R`:

```text
eLo = −floor(K / 2)
eHi = eLo + K − 1
core = [R − 1 + 2eLo, R + 2eHi]
guards = [core.start − 1, core.end + 1]
```

For `K = 7`, the core runs from `R−7` through `R+6` and the exterior checks are `R−8` and `R+7`. Every raw start in that interval must pass. It is insufficient to find seven passing points on one parity.

The planner retains the full width that fits the selected middle and continuous route constraints. A large Bait run is not cut to the requested minimum.

## Retail conversion

Let `r` be the verified PID-roll count and `R_T`, `R_B`, `R_C` be even before-A middle coordinates for Text, Bait and Ball. For Bait + Rock, let M be the encounter-method shift and L the calibrated first-phase adjustment.

```text
Phase1 = R_T / 2 + 291 − r + M + L
Phase2 = (R_B − R_T − 6) / 2
Phase3 = (R_C − R_B − 14) / 2
```

The first phase already includes the retail −7 reduction. The interstage six and fourteen raw calls are kept in the continuous ledger. Rock remains untimed.

For Ball-only, the first retail interval is:

```text
Phase1 = R_C / 2 + 288 − r + M + L
```

Here `R_C` is the before-A aim after subtracting the selected profile's Ball lag from the check aim. A language offset must not be lost by substituting an unadjusted check coordinate.

| Method | M | L for a higher lead | L for a same-level or lower lead |
|---|---:|---:|---:|
| Sweet Scent | 0 | 0 | +6 |
| Fishing | −207 | −44 | −38 |

M represents the change of encounter anchor from Sweet Scent A to Hook A. L is the correction relative to the previous phase value for that same method. Both are in timer frames. For calibration, the CLI JSON records L in `first_phase_adjustment`, the roll count in `encounter.pid_rolls` and the resulting timer values in `routes[].phases`. The method-specific base equals the first timer value minus L. A lead level equal to the target takes the same wild battle transition branch as a lower lead (`GetWildBattleTransition` in FRLG). The observed mGBA and retail cases are listed in [validation](VALIDATION.md).

## Reference fixture

Encounter `1BBD67B1`, previous `5707C576`, PID `6ECAE9F8`, four PID rolls, Adamant female Chansey level 23.

| Language | Before-A Text | Before-A Bait | Before-A Ball | Retail phases |
|---|---:|---:|---:|---|
| German | 6748 | 7910 | 36216 | 3661 / 578 / 14146 |
| English | 6748 | 7914 | 36224 | 3661 / 580 / 14148 |
| Japanese | 6750 | 101762 | 119312 | 3662 / 47503 / 8768 |
| Spanish | 6748 | 7906 | 36224 | 3661 / 576 / 14152 |
| French | 6748 | 7924 | 36218 | 3661 / 585 / 14140 |
| Italian | 6748 | 7934 | 36224 | 3661 / 590 / 14138 |

These fixed recipes are measured calibration references and are reconstructed independently by the regression tests. The rewritten search may select a different valid phase partition that exposes a wider Bait window at the same final catch target. The reference phases are therefore not an assertion about the first route returned by the new ranking.

For example, computed international routes satisfying a minimum of seven include:

| Language | Newly selected computed phases | Full guarded widths | Total advances |
|---|---|---|---:|
| German | 3661 / 6035 / 8689 | 7 / 31 / 8 | 18385 |
| English | 3661 / 6037 / 8691 | 7 / 31 / 8 | 18389 |
| Italian | 3661 / 6047 / 8681 | 7 / 31 / 8 | 18389 |

These preserve each profile's corresponding final catch and total time. The wider Bait phase supersedes the narrower fixed calibration partition in the search ranking. At a minimum of six, the Italian fixture also admits `3661 / 551 / 2114`, widths `6 / 17 / 6`, total 6,326 advances. These are calculated application outputs; they have not inherited the earlier recipes' retail-capture status.

The same score, `120 × weakestWidth − totalAdvances / 59.6555`, applies after candidate validity and dominance checks. One extra position in the weakest phase is valued at 120 seconds of waiting time. This exchange is an explicit preference; results describe the request's searched range, not a mathematical guarantee that a single time/tolerance preference is best for every user.

All routes meet the absolute per-phase floor of six. The first up to three result slots contain the highest-ranked recommendations independently of the chosen additional minimum. Remaining slots apply that minimum in every phase and retain their ranking order, excluding duplicate routes already recommended. The default five results therefore allow three leading recommendations and two additional matches. Raising the additional minimum changes the filtered matches, while leaving the first recommendations visible with their actual widths.

RAM injection values are finished before-A states. The first accepted-A sample is two raw calls later in battle. The retail-only −7 correction is not applied to RAM or TAS coordinates. The manual Ball timing measurements were intentionally made without Rock; full Bait + Rock route tests included untimed Rock.
