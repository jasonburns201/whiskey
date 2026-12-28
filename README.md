<div align="center">

<img src="source/0.2.4/launcher/src-tauri/icons/icon.png" width="96" height="96" alt="Whiskey launcher icon">

# Whiskey

**An Xbox Series translation layer for Windows, maintained by SoChilla.**

[**Download Whiskey.exe**](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe) · [Release history](https://github.com/jasonburns201/whiskey/releases) · [Build on Windows](docs/BUILD.md)

</div>

Whiskey runs a compatible Xbox Series title on Windows x64 using Direct3D 12. Bring your own title files. One Windows download installs the launcher, runtime, shaders, and supporting libraries.

<!-- whiskey:release:start -->
## What's new in 1.1.2

- GTX 9 and 10, RX 400, 500, Vega and 5000, with the game on a hard drive: loading is meant to be faster. Reads take in their neighbours and go in the order they lie on the disk, and if Windows is on an SSD, up to 16 GB of what was loaded is copied there for next time. Nothing changes for games on an SSD
- GTX 9 and 10, RX 400, 500, Vega and 5000: 6 GB cards such as the GTX 1060 get 192 MB of working memory for the world's shapes, not 128, important game data stays on the card when it is full, and more damaged reads are tried again
- NOT TESTED on such a card yet. Their shaders do not have to be made again, but the first start after this update takes some minutes longer
- GTX 16, RTX, RX 6000 and newer, Intel Arc: nothing new, the same as 1.1.1. The shaders do not have to be made again

[Earlier changes](CHANGELOG.md) · [Source for 1.1.2](source/1.1.2/Whiskey-1.1.2-source.zip)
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

**Development totals:** 18 versioned local builds · 111 compiled shaders in the runtime package.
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
