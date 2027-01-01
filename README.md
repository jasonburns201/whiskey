<div align="center">

<img src="source/0.2.4/launcher/src-tauri/icons/icon.png" width="96" height="96" alt="Whiskey launcher icon">

# Whiskey

**An Xbox Series translation layer for Windows, maintained by SoChilla.**

[**Download Whiskey.exe**](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe) · [Release history](https://github.com/jasonburns201/whiskey/releases) · [Build on Windows](docs/BUILD.md)

</div>

Whiskey runs a compatible Xbox Series title on Windows x64 using Direct3D 12. Bring your own title files. One Windows download installs the launcher, runtime, shaders, and supporting libraries.

<!-- whiskey:release:start -->
## What's new in 1.1.6

- **All cards** — Usual stays the default and plays as in 1.1.5. Its shaders do not have to be made again (key 2e23df24e840), and Native keeps the shaders it made for 1.1.5. Only the benchmark changed in both engines: it no longer slows down what it measures.
- **GTX 1060, other GTX 9/10 and older cards** — Nothing changes. Stay on Usual. No Native option for these cards.
- **GTX 16 and other cards without all required features** — Nothing changes. Use Usual.
- **RTX, recent Radeon and Arc (Native)** — More shaders are taken into memory before play on PCs with 20 GB of memory or more, from a longer list of what the game usually draws with. Shaders created beside a new one are loaded ahead of their first use. Some can still load in play.
- **RTX, recent Radeon and Arc (Native)** — Guards for known crashes of the game's own code: vehicles, road junctions, animated people, missing bones and menu pages. A save still being made when the game is closed is waited for. What stops a start early is now written to crashes.log.
- **AMD Ryzen 3000 processors (Native)** — A Native engine tuned for them is picked by itself. Every other processor gets the standard one.
- No higher fps is claimed. In two test flights each on a Ryzen 5 3600X with an RTX 3070 Ti both versions ran at about 20 to 21 fps; 1.1.6 had no freeze over 150 ms, 1.1.5 had three. Native is based on Darner by TrustNo1 and contributors, with work from Tequila and Mandy (native/NOTICE.md).

[Earlier changes](CHANGELOG.md) · [Source for 1.1.6](source/1.1.6/Whiskey-1.1.6-source.zip)
<!-- whiskey:release:end -->

## Get running

1. **Download and open [Whiskey.exe](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe).** It verifies the release files, installs them under `%LOCALAPPDATA%\Whiskey\run`, and sets up WebView2 if needed.
2. **Choose your title folder** in the launcher. Open **System → Runtimes** for graphics-card-specific components.
3. **Choose automatic updates.** Leave the checkbox on to check and repair files at launch. Turn it off to use your installed version. **Update now & launch** checks once and saves your preference. If your copy has no checkbox, download the latest Whiskey.exe once and replace your old download.

Already using the older PowerShell updater? Close Whiskey and place the downloaded executable one level above your existing `run` folder to update in place.

<!-- whiskey:stats:start -->
## Benchmark performance

No completed benchmark matching this release binary was found in the saved results.

[Per-pass FPS, frame pacing, VRAM, stutters, and PC telemetry](docs/BENCHMARK.md)

**Development totals:** 22 versioned local builds · 111 compiled shaders in the runtime package.
<!-- whiskey:stats:end -->

<details>
<summary><strong>Windows and graphics requirements</strong></summary>

| Component | Requirement |
| --- | --- |
| OS and processor | Windows 10 or 11 x64. Version 1.1.1 targets AMD and Intel processors with x86-64-v3 and AVX2. |
| Graphics | Upstream lists NVIDIA RTX or AMD Radeon RX 6000 and newer, with at least 8 GB VRAM. Radeon support is experimental. |
| Direct3D | Shader Model 6.6, enhanced barriers, Resource Binding Tier 3, and 32-lane waves. |
| Game data | Supply your own compatible Xbox Series title files. |

</details>

## Development and support

For a rendering or frame-pacing issue, include the Whiskey version, GPU, driver, graphics settings, and steps to reproduce it. Mention whether shader preparation had finished. [Report an issue](https://github.com/jasonburns201/whiskey/issues)

Whiskey builds on VODKA 0.9.1 by skuza and contributors and the larp/VIctory compatibility-layer work, with contributions from Vodka Continued and Hyperport. The core uses GPL-3.0-or-later. Third-party components retain their own notices. [Credits](docs/CREDITS.md) · [License](LICENSE) · [Upstream VODKA](https://github.com/skuza-oss/vodka)
