# Exeggscape Research Notes

## 1. Scope

Exeggscape models Safari Zone catch manipulation for Pokémon FireRed and LeafGreen.

The implementation contains 24 Safari species entries and supports:

- Ball only catch cluster search
- Complete Bait plus Rock route search
- International Safari flee rules
- The currently expected Japanese Safari bug behaviour
- Sweet Scent encounter timing
- Fishing encounter timing
- Method 1, Method 2 and Method 4 target verification

Retail validation has so far been performed only with the German version of Pokémon FireRed.

## 2. Research policy

A game behaviour is considered confirmed only when supported by appropriate emulator, TAS or retail evidence.

A mathematical model implemented in the program is not automatically considered validation of the corresponding game behaviour.

The source implementation was produced with AI assistance. Research measurements, requirements and acceptance evidence were supplied and checked by Pretend Passing.

## 3. FRLG LCRNG

The forward LCRNG transition is:

    next = seed × 0x41C64E6D + 0x6073 mod 2³²

The inverse transition is:

    previous = (seed − 0x6073) × 0xEEB9EB65 mod 2³²

The high 16 bits are:

    high16(seed) = seed >> 16

Stable Safari battles advance the LCRNG by two raw calls per GBA video frame.

## 4. PID verification

Exeggscape recognises targets produced through:

- Method 1
- Method 2
- Method 4

For a target with r accepted PID rolls:

    generationCalls = 5 + 2r

The generation call count is used when converting a raw cluster aim into an encounter timer interval.

The verification establishes the relationship between the Encounter Seed and PID. It does not independently establish the species, map, terrain, encounter slot, game version, language or IVs.

## 5. Encounter timing conversion

Let:

    a = raw cluster aim
    r = PID roll count
    g = 5 + 2r
    L = encounter lead

The nominal timer interval is:

    nominalTimer = round(a / 2 + L − g / 2)

Encounter leads:

| Encounter method | Lead |
| --- | ---: |
| Sweet Scent | 259 |
| Fishing | 52 |

The measured difference is:

    259 − 52 = 207

Fishing is anchored to A on the **Pokémon is on the hook** text.

## 6. Real time first interval correction

Real time EonTimer execution requires a reduction of 7 advances on the first displayed interval:

    displayedFirstInterval = nominalFirstInterval − 7

This applies only to:

- The Ball only displayed interval
- Bait plus Rock Phase 1

It does not apply to:

- Phase 2
- Phase 3
- Raw RNG coordinates
- TAS
- RAM injection
- Catch cluster boundaries
- Route geometry

This adjustment is performed automatically by Exeggscape and is not exposed as an end user instruction.

## 7. Safari catch factor

The base Safari catch factor is:

    baseFactor = floor(catchRate × 100 / 1275)

Bait modifies the factor:

    baitFactor = max(floor(baseFactor / 2), 3)

Rock then modifies the bait factor:

    finalFactor = min(baitFactor × 2, 20)

The final factor is used for the Bait plus Rock Safari Ball.

## 8. Shake threshold

For a catch factor f:

    effectiveCatchRate = floor(f × 1275 / 100)
    odds = floor(floor(effectiveCatchRate × 15 / 10) / 3)
    first = floor(sqrt(floor(16711680 / odds)))
    second = floor(sqrt(first))
    threshold = min(floor(1048560 / second), 65536)

A shake check succeeds when:

    high16(state) < threshold

The Safari Ball uses four consecutive raw shake checks.

## 9. Catch threshold table

| Catch rate | Base factor | Ball threshold | Bait factor | Final factor | Bait plus Rock threshold |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 30 | 2 | 30840 | 3 | 6 | 41942 |
| 45 | 3 | 34952 | 3 | 6 | 41942 |
| 60 | 4 | 37448 | 3 | 6 | 41942 |
| 75 | 5 | 38835 | 3 | 6 | 41942 |
| 90 | 7 | 43690 | 3 | 6 | 41942 |
| 120 | 9 | 45589 | 4 | 8 | 45589 |
| 190 | 14 | 52428 | 7 | 14 | 52428 |
| 225 | 17 | 55187 | 8 | 16 | 52428 |
| 235 | 18 | 55187 | 9 | 18 | 55187 |
| 255 | 20 | 55187 | 10 | 20 | 55187 |

Because the game uses integer factor calculations, Bait plus Rock does not improve every catch rate.

## 10. Safari flee factor

The base escape factor is:

    escapeFactor = max(floor(fleeRate × 100 / 1275), 2)
    baseFleePercent = escapeFactor × 5

The International Bait flee percentage is:

    baitEscapeFactor = max(floor(escapeFactor / 4), 1)
    baitFleePercent = baitEscapeFactor × 5

A flee check is safe when:

    high16(state) mod 100 >= fleePercent

## 11. Regional rule models

| Rule model | First flee check | Bait related flee check |
| --- | --- | --- |
| International | Species base flee percentage | Bait modified flee percentage |
| Japanese model | Species base flee percentage | Species base flee percentage |

The Japanese model represents the behaviour currently expected from the reported Japanese Safari Zone bug, where Bait and Rock alter catch factors without altering flee factors.

This is the current research model. It has not yet been confirmed on Japanese retail hardware.

The final Safari Ball threshold is produced by the same catch factor calculation in both regional models.

## 12. Species thresholds

| Species | Catch | Flee | Ball threshold | Bait plus Rock threshold | Base flee | International after Bait | Japanese model after Bait | Encounter |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Nidoran♀ | 235 | 50 | 55187 | 55187 | 15% | 5% | 15% | Sweet Scent |
| Nidorina | 120 | 75 | 45589 | 45589 | 25% | 5% | 25% | Sweet Scent |
| Nidoran♂ | 235 | 50 | 55187 | 55187 | 15% | 5% | 15% | Sweet Scent |
| Nidorino | 120 | 75 | 45589 | 45589 | 25% | 5% | 25% | Sweet Scent |
| Paras | 190 | 50 | 52428 | 52428 | 15% | 5% | 15% | Sweet Scent |
| Parasect | 75 | 75 | 38835 | 41942 | 25% | 5% | 25% | Sweet Scent |
| Venonat | 190 | 50 | 52428 | 52428 | 15% | 5% | 15% | Sweet Scent |
| Venomoth | 75 | 75 | 38835 | 41942 | 25% | 5% | 25% | Sweet Scent |
| Psyduck | 190 | 50 | 52428 | 52428 | 15% | 5% | 15% | Sweet Scent or fishing |
| Poliwag | 255 | 50 | 55187 | 55187 | 15% | 5% | 15% | Fishing |
| Slowpoke | 190 | 50 | 52428 | 52428 | 15% | 5% | 15% | Sweet Scent or fishing |
| Doduo | 190 | 50 | 52428 | 52428 | 15% | 5% | 15% | Sweet Scent |
| Exeggcute | 90 | 75 | 43690 | 41942 | 25% | 5% | 25% | Sweet Scent |
| Rhyhorn | 120 | 75 | 45589 | 45589 | 25% | 5% | 25% | Sweet Scent |
| Chansey | 30 | 125 | 30840 | 41942 | 45% | 10% | 45% | Sweet Scent |
| Kangaskhan | 45 | 125 | 34952 | 41942 | 45% | 10% | 45% | Sweet Scent |
| Goldeen | 225 | 50 | 55187 | 52428 | 15% | 5% | 15% | Fishing |
| Seaking | 60 | 75 | 37448 | 41942 | 25% | 5% | 25% | Fishing |
| Scyther | 45 | 125 | 34952 | 41942 | 45% | 10% | 45% | Sweet Scent |
| Pinsir | 45 | 125 | 34952 | 41942 | 45% | 10% | 45% | Sweet Scent |
| Tauros | 45 | 125 | 34952 | 41942 | 45% | 10% | 45% | Sweet Scent |
| Magikarp | 255 | 25 | 55187 | 55187 | 10% | 5% | 10% | Fishing |
| Dratini | 45 | 100 | 34952 | 41942 | 35% | 5% | 35% | Fishing |
| Dragonair | 45 | 125 | 34952 | 41942 | 45% | 10% | 45% | Fishing |

## 13. Final catch cluster construction

For every possible raw starting position, Exeggscape tests four consecutive shake states against the applicable catch threshold.

Consecutive successful starting positions are merged into a catch cluster.

Because a stable battle advances by two raw calls per video frame, the even and odd raw parity lanes are counted separately.

For a cluster from start to end:

    evenCount = number of even raw starting positions
    oddCount = number of odd raw starting positions
    finalClusterSize = min(evenCount, oddCount)

The final Safari Ball cluster size must independently satisfy the user selected Minimum safe cluster value.

## 14. Flee and Bait windows

The route planner searches the first flee and Bait windows independently from the final catch cluster.

A same parity candidate p is safe when:

    high16(state[p + offset]) mod 100 >= fleePercent

Recorded offsets:

| Window | Offset |
| --- | ---: |
| First wild text flee check | 7 |
| Bait related flee check | 0 |

The first flee and Bait window sizes must each independently satisfy the same user selected minimum. They may be larger than the final catch cluster and larger than one another.

## 15. Complete Bait plus Rock route

Recorded constants:

    firstAToStableRaw = 15
    baitToNextFleeAdvances = 310
    baitRockExtraRawCalls = 16
    minimumPhase1Nominal = 700
    minimumPhase2 = 600
    minimumPhase3 = 1792

1792 advances correspond to slightly more than 30 seconds.

For a final catch cluster aim:

    normalTotal = timerForRawAim(catchAim)
    routeTotal = normalTotal − baitRockExtraRawCalls / 2

Therefore:

    routeTotal = normalTotal − 8

For a selected first flee aim:

    phase1Nominal = timerForRawAim(fleeAim)
    phase1Displayed = phase1Nominal − 7

For a selected Bait aim:

    phase2 = (baitAim − fleeAim − 15) / 2 − 310

The remaining interval is:

    phase3 = routeTotal − phase1Nominal − phase2

The nominal Phase 1 value is used to construct the route. The real time display adjustment is applied only after the route has been calculated.

The route must satisfy:

    phase1Nominal >= 700
    phase2 >= 600
    phase3 >= 1792
    firstFleeWindowSize >= minimumSafe
    baitWindowSize >= minimumSafe
    finalCatchClusterSize >= minimumSafe

The three size checks are independent. Width in one window cannot compensate for a different window below the selected minimum.

## 16. Relationship between alternative routes

For a fixed encounter method, PID roll count and final catch cluster aim:

    routeTotal = constant

Different first flee and Bait aims redistribute that constant total between Phase 1, Phase 2 and Phase 3.

Therefore, two routes leading to the same final catch cluster have the same total time.

A route leading to a later final catch cluster has a longer total time.

Results are ranked so that the first route is normally the preferred proposal.

### Independent minimum example

Using Chansey with the default fixture:

    Encounter Seed: A58A0FBF
    PID: 6937DA48
    Rules: International
    Minimum safe cluster: 12
    Phase 1: 34036
    Phase 2: 607
    Phase 3: 42320
    Catch cluster: 153460 to 153483
    Catch aim: 153472
    Window sizes: 17 / 16 / 12

This route satisfies the minimum independently. The first flee window has 17 safe positions, the Bait window has 16 and the final catch cluster has 12. The configured value is a lower bound rather than a forced size for every displayed window.

## 17. Nidorino reference fixture

    Species: Nidorino
    Encounter Seed: A58A0FBF
    Previous Seed: 0928ECFC
    PID: 6937DA48
    Nature: Modest
    PID rolls: 15
    Generation calls: 35

Ball only reference:

    Catch cluster: 7274 to 7304
    Aim: 7289
    Final catch cluster size: 15
    Nominal timer: 3886
    Displayed real time timer: 3879

Current Bait plus Rock model output:

    International: 1001 / 607 / 2263
    Japanese model: 1001 / 649 / 2221

The Japanese values are expected model output and are not Japanese retail validation.

## 18. Fishing Dragonair reference fixture

    Species: Dragonair
    Encounter Seed: 6FEFA0E3
    Previous Seed: 7A7B3C30
    PID: 207903DC
    PID rolls: 3
    Generation calls: 11

Validated fishing route:

    Phase 1 displayed: 7372
    Phase 2: 605
    Phase 3: 5700
    First flee aim: 14664
    Bait aim: 16509
    Catch cluster: 27284 to 27297
    Catch aim: 27291
    Final catch cluster size: 7

Encounter timing comparison:

    Sweet Scent nominal Phase 1: 7586
    Fishing nominal Phase 1: 7379
    Fishing displayed Phase 1: 7372

The nominal Sweet Scent and fishing difference is exactly 207.

This fishing catch route was reproduced successfully on German FireRed retail hardware.

## 19. Retail evidence

German FireRed retail testing has confirmed:

- Ball only catch cluster manipulation
- Bait plus Rock catch manipulation
- The first interval real time adjustment
- Unchanged later Bait plus Rock phases
- The fishing encounter lead used by the Dragonair route
- Bait plus Rock execution across multiple species

Chansey and Parasect tests confirmed the connected Bait plus Rock mechanism across species.

## 20. Current validation limits

The following have not yet been tested by the creator:

- Pokémon LeafGreen
- Japanese retail
- Every non German game language

The Japanese rules mode remains an expected mathematical interpretation of the reported bug until Japanese retail evidence is available.

Fishing cast, dot and bite manipulation are outside the current catch route model.

## 21. Provenance

Exeggscape is an independent Go implementation using a native Win32 interface.

The program does not bundle source code or binaries from Ten Lines, PokéFinder, EonTimer, pret, mGBA or BizHawk.

These projects were used as references, research tools or validation tools.

The Go module currently uses no external Go dependencies.
