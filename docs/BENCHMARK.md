# Whiskey 1.0.7 benchmark

Latest completed **virage-reference** run matching the released runtime's SHA-256. Finished 2026-12-26 19:42 UTC.

| Average FPS | Median FPS | 1% low FPS | P95 frame time | P99 frame time |
| ---: | ---: | ---: | ---: | ---: |
| **21.0** | **21.4** | **10.7** | 71.0 ms | 83.8 ms |

**Test settings:** AMD Ryzen 5 3600X 6-Core Processor (12 threads), NVIDIA GeForce RTX 3070 Ti, 1920x1080, series-s, dlss performance, frame generation off.
<!-- overview:end -->

Across 9,445 timed frames: median frame time **46.8 ms**. Equal-weight average of pass FPS: **22.3 FPS**. Median FPS is 1,000 divided by median frame time in milliseconds. The 1% low uses 1,000 divided by the mean frame time of the slowest 1% of frames, rounded up to a whole frame.

| Pass / route | Frames | Average FPS | Median FPS | P50 ms | P95 ms | P99 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1. abismo-key-road | 1,941 | 32.3 | 32.8 | 30.5 | 36.2 | 41.3 |
| 2. vice-city-downtown-1 | 1,163 | 19.4 | 19.6 | 51.1 | 59.8 | 65.9 |
| 3. atlantic-coast | 1,329 | 22.1 | 22.2 | 45.0 | 52.8 | 57.1 |
| 4. port-gellhorn-road | 1,128 | 22.1 | 22.3 | 44.8 | 52.0 | 55.7 |
| 5. jason-house | 949 | 20.6 | 20.8 | 48.0 | 55.4 | 60.0 |
| 6. fast-drive | 2,935 | 17.1 | 17.1 | 58.6 | 80.4 | 93.1 |

**Benchmark VRAM:** median 4,775 MB, peak 5,320 MB, median budget 7,249 MB. Over-target samples: 0 of 11,353.

## Latest completed PC session for this version

Separate session, started 2026-12-26 12:32 (local log time). Recorded 10 minutes at 2-second intervals.

| PC log metric | Measurement |
| --- | --- |
| Average / slowest five-second window | 20.4 / 12.5 FPS |
| Stutters over 100 ms | 16 (1.8/min), longest 235 ms |
| CPU | AMD Ryzen 5 3600X 6-Core Processor, 91% busy (74% game, 17% other) |
| GPU | NVIDIA GeForce RTX 3070 Ti, 44% busy, peak 49 °C and 132 W (limit 290 W) |
| Peak GPU memory | 6.2 of 8.0 GB |
| System memory | 17.9 GB peak game usage, 2.0 GB minimum free of 24 GB |
| Disk 1 | 21% busy, peak 100%, slowest read 4 ms |
| Disk 2 | 0% busy, peak 17%, slowest read 0 ms |
| Bottleneck estimate from logger | processor 78% |
