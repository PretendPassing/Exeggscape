# Validation and release acceptance

## Completed calibration gate

The six-language dummy Chansey Bait + Rock gate was completed by Pretend Passing on **21 November 2026**. Each language had measured timing, a corresponding both-parity injection table and a completed retail capture.

| Language | Tested edition | Retail phases in advances |
|---|---|---|
| German | FireRed | 3661 / 578 / 14146 |
| English | LeafGreen | 3661 / 580 / 14148 |
| Japanese | FireRed 1.0 | 3662 / 47503 / 8768 |
| Spanish | LeafGreen | 3661 / 576 / 14152 |
| French | FireRed | 3661 / 585 / 14140 |
| Italian | LeafGreen | 3661 / 590 / 14138 |

The target was Encounter Seed `1BBD67B1` and PID `6ECAE9F8`. The three FireRed and three LeafGreen observations remain attributed to the editions actually tested. Other revisions are not silently marked tested. English emulator context identified LeafGreen Rev 1; unspecified revisions remain unspecified.

These six measured recipes are calibration references. The rewritten planner can select a different complete route with a wider available Bait window, even when the final catch target and total wait are unchanged. Regression reconstruction of a measured recipe and acceptance of a newly selected route are separate checks.

The screenshots and user reports establish the completed captures. They do not independently expose retail RNG RAM values, the consumed parity, every timing error or an exhaustive count of tested combinations.

## First-phase evidence for RC1

| Setup | Observation |
|---|---|
| Italian LeafGreen, Sweet Scent, Aquarhydon Lv. 25 against Chansey Lv. 26 | On December 3 the mGBA trace reached Text A at `7A6405DD` with 786 / 680 / 1809. The higher-lead first phase for this window is 780. |
| Italian LeafGreen, Seaking, `C6259EC3` / `6AB5ED80` | Retail higher-lead fishing report. For the recorded eight-frame Ball window the base is 977, giving 933 with −44. The same window at −38 computes to 939. |
| Spanish cartridge, lead Lv. 29 against Seaking Lv. 30 | Sergi reported a successful retail catch with −38. This is a separate target from the Italian Seaking. |
| Italian LeafGreen, Dratini, `7C321365` / `B4103324` | Retail report of a shiny Careful female Lv. 16 with a higher lead and −44. The exact chosen window was not recorded with the report. |
| Italian LeafGreen, Dragonair, `78ED014E` / `782DFF18` | The higher-lead regression reproduces 75414 / 873 / 4789 with input windows of 7 / 33 / 8. |
| Spanish game profile, Nidoran♀, `5DB1C7E4` / `02F8AE1C` | The Sweet Scent Ball-only reference row gives 10705 with 21 frames, ten on either side. This row comes from the planner screenshot. |

## Retail fishing reports

On 10 December 2026, Pretend Passing confirmed successful fishing runs on both French and English retail cartridges. The catches included Slowpoke, their first fishing test with that species.

Equal-level grouping follows the game’s transition branch. Automated regression cases cover both lead selections, all six game-language profiles, raw-state windows and corrected phase totals. The archived November reports describe Preview 4. The RC5 [test record](../verification/RC5.json) documents the final candidate. See the [1.0 release checks](../verification/v1.0.0.json) for the current build.
