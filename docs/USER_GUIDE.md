# Exeggscape User Guide

This guide explains how to use Exeggscape for Safari Zone catch manipulation in Pokémon FireRed and LeafGreen.

Retail testing has so far been performed only with the German version of Pokémon FireRed.

## 1. Requirements

Before using Exeggscape, prepare:

- Your target species
- Its Encounter Seed
- Its PID
- EonTimer
- Ten Lines or PokéFinder

Ten Lines is recommended for finding and checking the target.

## 2. Entering a target

1. Select the target species.
2. Enter the eight digit hexadecimal Encounter Seed.
3. Enter the eight digit hexadecimal PID.
4. Check the target information displayed below the inputs.

A matching target displays:

- Seed and PID verified
- Nature
- PID roll count
- Encounter method
- Method 1, Method 2 or Method 4 classification

Exeggscape verifies the relationship between the Encounter Seed and PID.

The selected species must still correspond to the encounter table from which the target was obtained.

## 3. Encounter methods

### Sweet Scent

Sweet Scent is used for encounters on land and while surfing.

Surfing does not require a separate timing model.

### Fishing

Fishing only species automatically use fishing timing.

These species use fishing automatically:

- Poliwag
- Goldeen
- Seaking
- Magikarp
- Dratini
- Dragonair

Psyduck and Slowpoke can be encountered through Sweet Scent or fishing. Exeggscape therefore displays an encounter method selector for these two species.

Fishing timing begins with A on the **Pokémon is on the hook** message.

The required fishing rod and encounter slot must be determined before using Exeggscape. Rod casting, dots and obtaining a bite are not part of the catch route.

## 4. Advanced options

### Maximum advances

Maximum advances determines how far Exeggscape searches for a valid result.

The default value is expected to be sufficient for normal use and can usually be left unchanged.

Increase it only when the current range does not produce a suitable result.

### Minimum safe cluster

This setting controls the required minimum size of every timed window in a complete route.

The recommended default is 12.

Lowering this value may produce a faster result, but it also reduces the timing tolerance of the first flee input, the Bait input and the final catch input.

A value such as 8 is significantly tighter and should be used at your own risk.

The minimum is enforced independently for the first flee window, the Bait window and the final Safari Ball catch cluster. The actual sizes may be larger than the selected minimum.

### Number of results

This determines how many route suggestions are displayed.

The first result is normally the best proposal and the route you will want to use.

Additional results provide alternatives. Multiple routes may lead to the same final catch cluster through different earlier timings.

If two routes use the same final catch cluster, their total time is also the same. Only their Phase 1, Phase 2 and Phase 3 distribution differs.

## 5. Ball only mode

1. Leave **Bait plus Rock** disabled.
2. Select **Find catch clusters**.
3. Select the first result.
4. Copy the displayed interval into EonTimer.
5. Perform the encounter manipulation.
6. Press A on Safari Ball at the final beep.

Use the displayed value exactly as shown.

Each result displays:

- Catch cluster boundaries
- Aim advance
- EonTimer interval
- Total time
- Final catch cluster size

## 6. Bait plus Rock mode

1. Enable **Bait plus Rock**.
2. Select the applicable rules model.
3. Select **Find best routes**.
4. Use the first displayed route unless you have a practical reason to choose an alternative.

Every row represents one complete connected route.

Values from different rows must not be combined.

### Phase 1

Press A on the wild Pokémon text at the Phase 1 beep.

### Phase 2

Select Bait and press A at the Phase 2 beep.

### Phase 3

Throw Rock during Phase 3.

Rock is untimed. Throw it early enough to return to Safari Ball comfortably.

Press A on Safari Ball at the final beep.

Use all three phase values exactly as displayed.

## 7. Reading the window sizes

A Bait plus Rock result displays three separate sizes:

    first flee window / Bait window / final catch cluster

For example:

    15 / 11 / 12

This means:

- The first flee window has a size of 15
- The Bait window has a size of 11
- The final catch cluster has a size of 12

The selected Minimum safe cluster value applies independently to all three values.

For example, `17 / 16 / 12` is valid with a selected minimum of `12`. Phase 1 and Phase 2 are larger than required, while the final catch cluster is exactly at the selected minimum.

## 8. Total time

Total time shows the complete wait represented by the selected result.

In Ball only mode, it is the time from the encounter timing anchor to the final Safari Ball input.

In Bait plus Rock mode, it is the complete duration represented by all three phases.

Routes using the same final catch cluster have the same total time, even when the individual phase values are distributed differently.

## 9. International and Japanese rules

The rules selector appears only in Bait plus Rock mode.

Ball only does not require a regional rule selection.

### International rules

Bait reduces the flee factor. Exeggscape uses the modified flee value when searching for the Bait route.

### Japanese rules

The Japanese mode applies the mathematical behaviour currently expected from the known Japanese Safari Zone bug.

Under this model, Bait and Rock change the catch factor but do not change the flee factor.

This model has not yet been validated on Japanese retail hardware.

## 10. Choosing a result

The results are already ranked.

In normal use, choose the first result.

A later result is useful only when you deliberately prefer a different phase distribution or the first result is inconvenient for your execution.

If several results use the same final catch cluster, none of them shortens the total wait. They only provide different earlier timing options.

## 11. Compatibility and validation

Exeggscape is designed for Pokémon FireRed and LeafGreen.

Both games use the same underlying Safari and RNG mechanics, so LeafGreen compatibility is expected.

Direct retail testing by the creator has so far covered only the German version of Pokémon FireRed.

No other game language has been tested.

The Japanese rules model has not yet been validated on Japanese retail hardware.

## 12. Reporting a result

A useful test report should include:

- Game version
- Game language
- Retail hardware or emulator
- Species
- Encounter method
- Fishing rod when applicable
- Encounter Seed
- PID
- Selected rules model
- All displayed phase values
- All displayed window sizes
- Whether every input succeeded
- The point where a failed route stopped
- Video evidence when available

For support, test reports and discussion, join [Pretend Passing's Pomeg Berry Corruption Cult](https://discord.gg/uxn3JbkaNr).
