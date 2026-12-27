<div align="center">

<img src="source/0.2.4/launcher/src-tauri/icons/icon.png" width="96" height="96" alt="Whiskey launcher icon">

# Whiskey

**An Xbox Series translation layer for Windows, maintained by SoChilla.**

[**Download Whiskey.exe**](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe) · [Release history](https://github.com/jasonburns201/whiskey/releases) · [Build on Windows](docs/BUILD.md)

</div>

Whiskey runs a compatible Xbox Series title on Windows x64 using Direct3D 12. Bring your own title files. One Windows download installs the launcher, runtime, shaders, and supporting libraries.

<!-- whiskey:release:start -->
## What's new in 1.1.1

- GTX 9 and 10, RX 400, 500, Vega and 5000: a section of their own that is meant to draw what was missing. It turns on by itself on these cards and sleeps on all others. NOT TESTED on such a card yet. These cards make their shaders once more; new since 1.1.0: that goes faster. The first start still takes long, so leave it running
- GTX 16, RTX, RX 6000 and newer, Intel Arc: the shaders do not have to be made again. 1.1.0 ran as fast as 1.0.7 on an RTX 3070 Ti, with fewer clear stutters
- All cards: a fix for a rare crash that all earlier versions have, and Whiskey now also runs on Intel processors when it was built on an AMD one
- All cards: more room for materials (46 MiB more of the card's memory), and locks that sleep sooner on processors of up to 16 threads
- All cards: shaders the game has never drawn stay on the disk until enough of the PC's memory is free. Cards with more than 8 GB keep more memory free for the world

[Earlier changes](CHANGELOG.md) · [Source for 1.1.1](source/1.1.1/Whiskey-1.1.1-source.zip)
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

**Development totals:** 17 versioned local builds · 111 compiled shaders in the runtime package.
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
