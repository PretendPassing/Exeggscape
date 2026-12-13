# Exeggscape

You hit your shiny in the Safari Zone. **When do you throw the ball?**

Exeggscape turns your planned encounter into a timed catch route for EonTimer. It runs on Windows x64 and is built exclusively for original **Pokémon FireRed and LeafGreen** GBA cartridges. Switch versions are unsupported.

[**Windows downloads · current alpha**](https://github.com/PretendPassing/Exeggscape/releases) · [**Video guide · 6:06**](docs/media/Exeggscape-Guide.mp4?raw=true) · [Written guide](docs/USER_GUIDE.md) · [Discord](https://discord.gg/uxn3JbkaNr)

[![Exeggscape 1.0 video guide — Safari Zone catch RNG](docs/media/cover.jpg)](docs/media/Exeggscape-Guide.mp4?raw=true)

## Plan a catch

1. Pick your game language and species. Copy the **Encounter Seed** and **PID** from the same result in Ten Lines or PokéFinder.
2. Compare your lead’s level with the target’s. Check the encounter method, choose a catch mode and select **Find routes**.
3. Choose a route. In EonTimer’s **Custom** tab (**C** in RC6), add the catch phases after your encounter phases. Set each new phase to **Advances** and paste its value into **Target**.

**Ball only** adds one phase. Press A on Safari Ball at the final signal.

**Bait + Rock** adds three phases and can shorten the wait, especially for rare targets. Confirm the wild text at the end of phase 1 and throw bait at the end of phase 2. Let phase 3 run. Throw one rock when the menu returns. The last signal is for the Safari Ball.

If a catch keeps failing, [share your Encounter Seed and PID](https://discord.gg/uxn3JbkaNr). Successful retail reports help too.

<details>
<summary>Credits and project notes</summary>

Created and researched by [Pretend Passing](https://github.com/PretendPassing). Special thanks to **Sergi** for retail testing and **ddeeffgg** for explaining the wild text flee check.

Thanks to the teams behind [Ten Lines](https://github.com/lincoln-lm/ten-lines), PokéFinder, EonTimer, pret/pokefirered, mGBA and BizHawk. The Windows implementation was developed with Codex and ChatGPT under Pretend Passing’s direction.

[Research](docs/RESEARCH.md) · [MIT licence for the code](LICENSE)

Unofficial fan project. Pokémon belongs to its respective owners. No ROMs are included.

</details>
