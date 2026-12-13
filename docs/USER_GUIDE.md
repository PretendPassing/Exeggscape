# Using Exeggscape 1.0

The planner is designed for the original FireRed and LeafGreen Game Boy Advance cartridges. Switch versions are unsupported.

Choose the language of your cartridge and the wild species. Under **Catch mode**, select **Ball only** or **Bait + Rock**. Exeggscape selects the encounter method automatically when only one is available. For Slowpoke or Psyduck, choose **Sweet Scent** or **Fishing**. Enter the eight-digit hexadecimal Encounter Seed and PID for that same Pokémon. In the target form, compare the first Pokémon in your party that can battle with the wild target. Choose **Overleveled lead** if yours is higher, or **Same or underleveled lead** if it is equal or lower. The game uses their levels to choose the battle intro, which changes catch timing. Choose a lead level for each new target before searching. The interface language can be changed independently.

## Find the Encounter Seed and PID

Choose one search result and use both values from that Pokémon.

| Tool | Encounter Seed | PID |
|---|---|---|
| Ten Lines | Copy **Seed** from the Pokémon’s **Searcher** row. If you used that row’s **Initial Seed** button, look in the **Target Seed** field. | Copy the PID shown with that Pokémon, for example in its **Searcher** row. |
| PokéFinder | Open **Gen 3 Wild → Searcher** and copy **Seed** from the Pokémon’s row. | Copy **PID** from that same row. |

Point to **Encounter Seed** or **PID**, or focus the field with Tab, to see a Ten Lines example in the **Info View**. The outlined column shows where to look for your own value.

## Set up the timer

1. Open the **C** tab in **EonTimer RC6** or **Custom** in **EonTimer RC8**. Enter **Seed ms** in phase 1 (**ms**) and **Target Advance** in phase 2 (**Advances**). Select the console mode for your hardware.
2. Select **Find routes** and choose a route in Exeggscape. Below the encounter phases in EonTimer, click **+** once for **Ball only** to add Safari Ball A. For **Bait + Rock**, click **+** three times to add Text A, Bait A and Safari Ball A in that order.
3. Set **Unit** to **Advances** in each new catch phase. Copy the corresponding Exeggscape value into its **Target**.
4. Start the first added phase at the input that triggers the target encounter. For **Sweet Scent**, press A to use the move. For **Fishing**, press A to close the hooked-Pokémon message. The cast, dots and bite reaction come before Hook A.

![EonTimer RC6 and RC8. Green outlines show the top-right tab, Unit in a phase set to Advances, and the plus button below the phase list.](images/eontimer-rc6-rc8.png)

Hover over a phase heading or its copy button, or use Tab to focus the button. The Info View explains the in-game action and shows the complete English game screen. The tab is C (Custom) in EonTimer RC6 and Custom in RC8. One screenshot shows the shared phase editor with +, Unit and Target. The outline marks the message, BAIT or BALL for that phase. In Bait + Rock, point to the instruction below the buttons to see ROCK selected during phase 3.

## In the game

**Ball only** adds one catch phase. Select Safari Ball and press A on the last beep of that phase.

**Bait + Rock** adds three catch phases. Press A on the last beep of each phase.

| Phase | During the interval | At the final beep of the phase |
|---|---|---|
| 1 · Encounter text | Wait at the wild Pokémon’s appearance text. | Press A to confirm the text. |
| 2 · Bait | Select Bait. | Press A to throw bait. |
| 3 · Safari Ball | After Bait A ends phase 2, let phase 3 run. Throw one rock as soon as the menu returns, then select Safari Ball. | Press A to throw the Safari Ball. |

Throw the rock when the menu returns. There is no separate signal for it. Leave enough time to select Safari Ball before the final signal.

## If the target flees

A single missed input can cost a catch. For **Bait + Rock**, check the timing of the action that came before the escape.

| When it flees | Check this input first |
|---|---|
| After the bait | Text A, at the end of catch phase 1 |
| After the rock | Bait A, at the end of catch phase 2 |
| After the ball | Safari Ball A, at the end of catch phase 3 |

For **Ball only**, check Safari Ball A. Double-check the game language, lead level, Encounter Seed and PID, then try again. If it keeps happening, [send the Encounter Seed and PID](https://discord.gg/uxn3JbkaNr) and tell us which step failed. Successful retail reports help too.

## Read a result

**Added time** runs from the encounter input to the last Safari Ball beep. Each action column gives its own Advances and approximate duration.

**Timing window (frames)** shows the narrowest input window on that route. The selected route gives the early and late allowance under each copy button. A 21-frame window centered at 10,705 covers 10,695 through 10,715 inclusive. A window of 8 allows four frames early and three late.

Set the minimum timing window and maximum number of routes in the search form. Open **Quick guide** at the bottom right of the window. The first three recommendations use a minimum of six frames in every phase. The minimum you set applies to every phase of additional matches. The results limit counts both recommendations and additional matches. When you use Tab or Shift+Tab, the active input has an outline and **Info View** describes that field. Moving the pointer brings back hover help. Select the Info View heading to collapse or reopen it. It starts open each time you launch Exeggscape. **Quick guide** covers both **Ball only** and **Bait + Rock** and shows the starting input for your selected encounter. Bait + Rock can give you a shorter route for rare Pokémon and sometimes for common targets too.
