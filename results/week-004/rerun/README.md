# Week 004 rerun

Medians of five runs per configuration. Speedup uses the sequential time at the same GOMAXPROCS. Efficiency uses the one-worker time for the same architecture divided by worker count and elapsed time.

| P | Configuration | ns/tx | Million tx/s | Speedup | Efficiency | B/batch | Allocs/batch |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | ChannelCapacity/capacity=0 | 85.65 | 11.68 | 0.065× | — | 160 | 2 |
| 1 | ChannelCapacity/capacity=1 | 64.60 | 15.48 | 0.086× | — | 208 | 2 |
| 1 | ChannelCapacity/capacity=1024 | 24.22 | 41.28 | 0.229× | — | 49200 | 2 |
| 1 | ChannelCapacity/capacity=128 | 31.01 | 32.25 | 0.179× | — | 5424 | 2 |
| 1 | ChannelCapacity/capacity=16 | 32.13 | 31.13 | 0.173× | — | 816 | 2 |
| 1 | ChannelCapacity/capacity=8192 | 24.16 | 41.38 | 0.229× | — | 335920 | 2 |
| 1 | FanIn/workers=1 | 26.72 | 37.43 | 0.208× | 100.0% | 5624 | 7 |
| 1 | FanIn/workers=16 | 25.23 | 39.64 | 0.220× | 6.6% | 6344 | 37 |
| 1 | FanIn/workers=2 | 27.06 | 36.96 | 0.205× | 49.4% | 5672 | 9 |
| 1 | FanIn/workers=4 | 26.64 | 37.54 | 0.208× | 25.1% | 5768 | 13 |
| 1 | FanIn/workers=8 | 25.01 | 39.99 | 0.222× | 13.4% | 5960 | 21 |
| 1 | Sequential | 5.54 | 180.38 | 1.000× | — | 0 | 0 |
| 1 | WorkerPool/workers=1 | 25.27 | 39.57 | 0.219× | 100.0% | 5560 | 6 |
| 1 | WorkerPool/workers=16 | 26.26 | 38.08 | 0.211× | 6.0% | 7232 | 36 |
| 1 | WorkerPool/workers=2 | 25.00 | 39.99 | 0.222× | 50.5% | 5664 | 8 |
| 1 | WorkerPool/workers=4 | 25.32 | 39.50 | 0.219× | 25.0% | 5888 | 12 |
| 1 | WorkerPool/workers=8 | 24.95 | 40.08 | 0.222× | 12.7% | 6336 | 20 |
| 2 | ChannelCapacity/capacity=0 | 89.03 | 11.23 | 0.062× | — | 160 | 2 |
| 2 | ChannelCapacity/capacity=1 | 68.33 | 14.64 | 0.080× | — | 208 | 2 |
| 2 | ChannelCapacity/capacity=1024 | 33.20 | 30.12 | 0.166× | — | 49201 | 2 |
| 2 | ChannelCapacity/capacity=128 | 27.35 | 36.57 | 0.201× | — | 5424 | 2 |
| 2 | ChannelCapacity/capacity=16 | 32.70 | 30.58 | 0.168× | — | 816 | 2 |
| 2 | ChannelCapacity/capacity=8192 | 49.10 | 20.37 | 0.112× | — | 335921 | 2 |
| 2 | FanIn/workers=1 | 28.40 | 35.21 | 0.194× | 100.0% | 5624 | 7 |
| 2 | FanIn/workers=16 | 72.36 | 13.82 | 0.076× | 2.5% | 6346 | 37 |
| 2 | FanIn/workers=2 | 30.79 | 32.47 | 0.179× | 46.1% | 5678 | 9 |
| 2 | FanIn/workers=4 | 46.45 | 21.53 | 0.118× | 15.3% | 5768 | 13 |
| 2 | FanIn/workers=8 | 73.99 | 13.52 | 0.074× | 4.8% | 5960 | 21 |
| 2 | Sequential | 5.50 | 181.87 | 1.000× | — | 0 | 0 |
| 2 | WorkerPool/workers=1 | 27.46 | 36.41 | 0.200× | 100.0% | 5560 | 6 |
| 2 | WorkerPool/workers=16 | 67.89 | 14.73 | 0.081× | 2.5% | 7232 | 36 |
| 2 | WorkerPool/workers=2 | 31.04 | 32.21 | 0.177× | 44.2% | 5664 | 8 |
| 2 | WorkerPool/workers=4 | 45.67 | 21.90 | 0.120× | 15.0% | 5888 | 12 |
| 2 | WorkerPool/workers=8 | 71.84 | 13.92 | 0.077× | 4.8% | 6336 | 20 |
| 4 | ChannelCapacity/capacity=0 | 90.92 | 11.00 | 0.061× | — | 165 | 2 |
| 4 | ChannelCapacity/capacity=1 | 69.67 | 14.35 | 0.080× | — | 212 | 2 |
| 4 | ChannelCapacity/capacity=1024 | 28.78 | 34.74 | 0.194× | — | 49203 | 2 |
| 4 | ChannelCapacity/capacity=128 | 26.36 | 37.94 | 0.212× | — | 5424 | 2 |
| 4 | ChannelCapacity/capacity=16 | 33.78 | 29.61 | 0.165× | — | 819 | 2 |
| 4 | ChannelCapacity/capacity=8192 | 52.82 | 18.93 | 0.106× | — | 335932 | 2 |
| 4 | FanIn/workers=1 | 26.46 | 37.79 | 0.211× | 100.0% | 5624 | 7 |
| 4 | FanIn/workers=16 | 47.94 | 20.86 | 0.116× | 3.5% | 6364 | 37 |
| 4 | FanIn/workers=2 | 36.68 | 27.26 | 0.152× | 36.1% | 5677 | 9 |
| 4 | FanIn/workers=4 | 46.66 | 21.43 | 0.120× | 14.2% | 5775 | 13 |
| 4 | FanIn/workers=8 | 47.16 | 21.21 | 0.118× | 7.0% | 5977 | 21 |
| 4 | Sequential | 5.58 | 179.32 | 1.000× | — | 0 | 0 |
| 4 | WorkerPool/workers=1 | 27.38 | 36.52 | 0.204× | 100.0% | 5561 | 6 |
| 4 | WorkerPool/workers=16 | 52.24 | 19.14 | 0.107× | 3.3% | 7254 | 36 |
| 4 | WorkerPool/workers=2 | 36.46 | 27.43 | 0.153× | 37.6% | 5670 | 8 |
| 4 | WorkerPool/workers=4 | 46.46 | 21.53 | 0.120× | 14.7% | 5899 | 12 |
| 4 | WorkerPool/workers=8 | 47.29 | 21.15 | 0.118× | 7.2% | 6366 | 20 |
