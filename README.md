<div align="center">

<img src="source/0.2.4/launcher/src-tauri/icons/icon.png" width="96" height="96" alt="Whiskey launcher icon">

# Whiskey

**An Xbox Series translation layer for Windows, maintained by SoChilla.**

[**Download Whiskey.exe**](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe) · [Release history](https://github.com/jasonburns201/whiskey/releases) · [Build on Windows](docs/BUILD.md)

</div>

Whiskey runs a compatible Xbox Series title on Windows x64 using Direct3D 12. Bring your own title files. One Windows download installs the launcher, runtime, shaders, and supporting libraries.

<!-- whiskey:release:start -->
## What's new in 1.0.7

- Smoother driving on the maintainer's PC (Ryzen 5 3600X, RTX 3070 Ti). Pauses over 100 ms fell from 7.1 to 1.7 a minute against 1.0.4, and average FPS rose from 19.0 to 21.0. That is one run each, and other programs were slightly quieter during the 1.0.7 run.
- **Shader cache:** keep it. This update does not require shaders to be prepared again on any graphics card.
- **All cards:** a frame spends at most 3 ms on texture detail, and the rest waits for the next frame. In the test's fast-drive route this appeared to account for most of the improvement.
- **All cards:** recording threads interfere with each other less, queued game threads give up their processor time while waiting, input buffers are set only when they change, and graphics memory cleanup no longer holds up the frame.
- **All cards:** a loading turn that finds no free slot is retried.
- **FSR frame generation:** a camera cut shows the current picture instead of an older one. **XeSS frame generation:** it resumes from the second frame with inputs after a pause. Neither has been tested in play yet.
- **GeForce RTX 20, 30, 40 and 50:** DLSS frame generation is unchanged. RTX 40 and 50, Radeon and Arc cards have not been tested by the maintainer.
- Test switches left over from a benchmark no longer reach normal play.
- Based on 1.0.4. The changes from the unpublished 1.0.5 and 1.0.6 builds are not included.

[Earlier changes](CHANGELOG.md) · [Source for 1.0.7](source/1.0.7/Whiskey-1.0.7-source.zip)
<!-- whiskey:release:end -->

## Get running

1. **Download and open [Whiskey.exe](https://github.com/jasonburns201/whiskey/releases/latest/download/Whiskey.exe).** It verifies the release files, installs them under `%LOCALAPPDATA%\Whiskey\run`, and sets up WebView2 if needed.
2. **Choose your title folder** in the launcher. Open **System → Runtimes** for graphics-card-specific components.
3. **Use the same executable next time.** It checks for updates and repairs missing or changed managed files before launch.

Already using the older PowerShell updater? Close Whiskey and place the downloaded executable one level above your existing `run` folder to update in place.

<!-- whiskey:stats:start -->
## Benchmark performance

Latest completed **virage-reference** run matching the released runtime's SHA-256. Finished 2026-12-26 19:42 UTC.

| Average FPS | Median FPS | 1% low FPS | P95 frame time | P99 frame time |
| ---: | ---: | ---: | ---: | ---: |
| **21.0** | **21.4** | **10.7** | 71.0 ms | 83.8 ms |

**Test settings:** AMD Ryzen 5 3600X 6-Core Processor (12 threads), NVIDIA GeForce RTX 3070 Ti, 1920x1080, series-s, dlss performance, frame generation off.

[Per-pass FPS, frame pacing, VRAM, stutters, and PC telemetry](docs/BENCHMARK.md)

**Development totals:** 14 versioned local builds · 111 compiled shaders in the runtime package.
<!-- whiskey:stats:end -->

<details>
<summary><strong>Windows and graphics requirements</strong></summary>

| Component | Requirement |
| --- | --- |
| OS and processor | Windows 10 or 11 x64. The download is built for AMD Ryzen 3000 and newer. It can close with an illegal instruction error on Intel processors, which need [a build of their own](docs/BUILD.md) (x86-64-v3 with AVX2). |
| Graphics | Upstream lists NVIDIA RTX or AMD Radeon RX 6000 and newer, with at least 8 GB VRAM. Radeon support is experimental. |
| Direct3D | Shader Model 6.6, enhanced barriers, Resource Binding Tier 3, and 32-lane waves. |
| Game data | Supply your own compatible Xbox Series title files. |

</details>

## Development and support

For a rendering or frame-pacing issue, include the Whiskey version, GPU, driver, graphics settings, and steps to reproduce it. Mention whether shader preparation had finished. [Report an issue](https://github.com/jasonburns201/whiskey/issues)

Whiskey builds on VODKA 0.9.1 by skuza and contributors and the larp/VIctory compatibility-layer work, with contributions from Vodka Continued and Hyperport. The core uses GPL-3.0-or-later. Third-party components retain their own notices. [Credits](docs/CREDITS.md) · [License](LICENSE) · [Upstream VODKA](https://github.com/skuza-oss/vodka)
