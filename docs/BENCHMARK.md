# Whiskey 1.1.0 benchmark

Latest completed **virage-reference** run matching the released runtime's SHA-256. Finished 2026-12-27 08:27 UTC.

| Average FPS | Median FPS | 1% low FPS | P95 frame time | P99 frame time |
| ---: | ---: | ---: | ---: | ---: |
| **17.1** | **17.7** | **8.5** | 91.8 ms | 109.0 ms |

**Test settings:** AMD Ryzen 5 3600X 6-Core Processor (12 threads), NVIDIA GeForce RTX 3070 Ti, 1920x1080, series-s, dlss performance, frame generation off.
<!-- overview:end -->

Across 7,692 timed frames: median frame time **56.6 ms**. Equal-weight average of pass FPS: **18.4 FPS**. Median FPS is 1,000 divided by median frame time in milliseconds. The 1% low uses 1,000 divided by the mean frame time of the slowest 1% of frames, rounded up to a whole frame.

| Pass / route | Frames | Average FPS | Median FPS | P50 ms | P95 ms | P99 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1. abismo-key-road | 1,622 | 27.0 | 27.4 | 36.5 | 44.4 | 49.8 |
| 2. vice-city-downtown-1 | 929 | 15.5 | 15.6 | 64.0 | 75.3 | 83.4 |
| 3. atlantic-coast | 1,112 | 18.5 | 18.7 | 53.4 | 65.9 | 76.4 |
| 4. port-gellhorn-road | 944 | 18.5 | 18.7 | 53.5 | 63.5 | 70.7 |
| 5. jason-house | 797 | 17.3 | 17.5 | 57.1 | 69.2 | 79.0 |
| 6. fast-drive | 2,288 | 13.3 | 13.5 | 74.1 | 105.3 | 120.4 |

**Benchmark VRAM:** median 4,788 MB, peak 5,400 MB, median budget 7,249 MB. Over-target samples: 0 of 9,372.

## Latest completed PC session for this version

Separate session, started 2026-12-27 01:34 (local log time). Recorded 11 minutes at 2-second intervals.

| PC log metric | Measurement |
| --- | --- |
| Average / slowest five-second window | 16.7 / 10.8 FPS |
| Stutters over 100 ms | 130 (14.7/min), longest 263 ms |
| CPU | AMD Ryzen 5 3600X 6-Core Processor, 95% busy (62% game, 33% other) |
| GPU | NVIDIA GeForce RTX 3070 Ti, 43% busy, peak 48 °C and 127 W (limit 290 W) |
| Peak GPU memory | 6.3 of 8.0 GB |
| System memory | 18.3 GB peak game usage, 2.1 GB minimum free of 24 GB |
| Disk 1 | 20% busy, peak 100%, slowest read 5 ms |
| Disk 2 | 0% busy, peak 0%, slowest read 0 ms |
| Bottleneck estimate from logger | processor 91% |
