# Whiskey 1.1.3 benchmark

Latest completed **virage-reference** run matching the released runtime's SHA-256. Finished 2026-12-29 07:49 UTC.

| Average FPS | Median FPS | 1% low FPS | P95 frame time | P99 frame time |
| ---: | ---: | ---: | ---: | ---: |
| **17.1** | **17.6** | **8.1** | 90.4 ms | 109.1 ms |

**Test settings:** AMD Ryzen 5 3600X 6-Core Processor (12 threads), NVIDIA GeForce RTX 3070 Ti, 1920x1080, series-s, dlss quality, frame generation off.
<!-- overview:end -->

Across 7,683 timed frames: median frame time **56.8 ms**. Equal-weight average of pass FPS: **18.3 FPS**. Median FPS is 1,000 divided by median frame time in milliseconds. The 1% low uses 1,000 divided by the mean frame time of the slowest 1% of frames, rounded up to a whole frame.

| Pass / route | Frames | Average FPS | Median FPS | P50 ms | P95 ms | P99 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1. abismo-key-road | 1,626 | 27.0 | 27.4 | 36.5 | 44.7 | 52.0 |
| 2. vice-city-downtown-1 | 964 | 16.1 | 16.3 | 61.3 | 72.6 | 83.4 |
| 3. atlantic-coast | 1,093 | 18.2 | 18.3 | 54.7 | 64.5 | 71.2 |
| 4. port-gellhorn-road | 918 | 18.0 | 18.3 | 54.7 | 65.9 | 74.8 |
| 5. jason-house | 802 | 17.4 | 17.7 | 56.4 | 70.0 | 85.6 |
| 6. fast-drive | 2,280 | 13.3 | 13.3 | 75.2 | 103.1 | 125.2 |

**Benchmark VRAM:** median 5,224 MB, peak 5,715 MB, median budget 6,678 MB. Over-target samples: 0 of 9,546.

## Latest completed PC session for this version

Separate session, started 2026-12-29 00:39 (local log time). Recorded 10 minutes at 2-second intervals.

| PC log metric | Measurement |
| --- | --- |
| Average / slowest five-second window | 16.3 / 9.9 FPS |
| Stutters over 100 ms | 164 (18.6/min), longest 202 ms |
| CPU | AMD Ryzen 5 3600X 6-Core Processor, 95% busy (66% game, 29% other) |
| GPU | NVIDIA GeForce RTX 3070 Ti, 49% busy, peak 55 °C and 166 W (limit 290 W) |
| Peak GPU memory | 7.3 of 8.0 GB |
| System memory | 18.2 GB peak game usage, 2.4 GB minimum free of 24 GB |
| Disk 1 | 18% busy, peak 100%, slowest read 2 ms |
| Disk 2 | 0% busy, peak 17%, slowest read 0 ms |
| Bottleneck estimate from logger | processor 96% |
