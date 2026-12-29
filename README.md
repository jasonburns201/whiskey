<div align="center">

<img src="source/0.2.4/launcher/src-tauri/icons/icon.png" width="96" height="96" alt="Whiskey launcher icon">

# Whiskey

**An Xbox Series translation layer for Windows, maintained by SoChilla.**

[**Download Whiskey.exe**](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe) · [Release history](https://github.com/jasonburns201/whiskey/releases) · [Build on Windows](docs/BUILD.md)

</div>

Whiskey runs a compatible Xbox Series title on Windows x64 using Direct3D 12. Bring your own title files. One Windows download installs the launcher, runtime, shaders, and supporting libraries.

<!-- whiskey:release:start -->
## What's new in 1.1.3

- Whiskey now finds new versions on GitHub by itself: press Update & Restart and it downloads the new version, checks it, replaces the old one and opens again. No more trips to the web page, and only the newest version stays in Whiskey's folder
- All cards: a crash that could close the game after it moved you somewhere else (seen at the second teleport of the benchmark, and once on Dec 26) is fixed
- All cards: fixes for the game standing still and closing 30 seconds later, and for freezes and crashes in long sessions. If it still freezes, the log now says where every part of the game stood
- GeForce RTX: a graphics fault measured on an RTX 3070 Ti is fixed (copies that ran before their data was ready), ray reconstruction gets the 32 sample positions NVIDIA asks for instead of 18, and DLSS frame generation no longer runs beside the showing of a frame
- All cards: shorter waits for the graphics card, and memory for small copies made ahead of time
- GTX 9 and 10, RX 400, 500, Vega and 5000: the 6 GB fix announced for 1.1.2 did not turn on. It does now. NOT TESTED on such a card yet
- The shaders do not have to be made again on any card

[Earlier changes](CHANGELOG.md) · [Source for 1.1.3](source/1.1.3/Whiskey-1.1.3-source.zip)
<!-- whiskey:release:end -->

## Get running

1. **Download and open [Whiskey.exe](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe).** It verifies the release files, installs them under `%LOCALAPPDATA%\Whiskey\run`, and sets up WebView2 if needed.
2. **Choose your title folder** in the launcher. Open **System → Runtimes** for graphics-card-specific components.
3. **Choose automatic updates.** Leave the checkbox on to check and repair files at launch. Turn it off to use your installed version. **Update now & launch** checks once and saves your preference. If your copy has no checkbox, download the latest Whiskey.exe once and replace your old download.

Already using the older PowerShell updater? Close Whiskey and place the downloaded executable one level above your existing `run` folder to update in place.

<!-- whiskey:stats:start -->
## Benchmark performance

Latest completed **virage-reference** run matching the released runtime's SHA-256. Finished 2026-12-29 07:49 UTC.

| Average FPS | Median FPS | 1% low FPS | P95 frame time | P99 frame time |
| ---: | ---: | ---: | ---: | ---: |
| **17.1** | **17.6** | **8.1** | 90.4 ms | 109.1 ms |

**Test settings:** AMD Ryzen 5 3600X 6-Core Processor (12 threads), NVIDIA GeForce RTX 3070 Ti, 1920x1080, series-s, dlss quality, frame generation off.

[Per-pass FPS, frame pacing, VRAM, stutters, and PC telemetry](docs/BENCHMARK.md)

**Development totals:** 19 versioned local builds · 111 compiled shaders in the runtime package.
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
