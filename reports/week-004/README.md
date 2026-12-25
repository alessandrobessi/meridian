# 004 · Measuring a Go worker pool

**Keep the sequential loop for validation and aggregation of in-memory records.** It led all 48 pipeline configurations. At GOMAXPROCS=1, one batch took 0.554 ms sequentially and 2.416 ms through the fastest pipeline. That is a 4.36× throughput advantage.

## Results

[Commit a3e87a0](https://github.com/alessandrobessi/meridian/tree/a3e87a0143564eb332364a015e04353945e56455) contains [255 measurements](../../results/week-004/rerun/bench.txt) from Linux ARM64. Each cell below shows millions of transactions per second, calculated from the median batch time of five runs. P is GOMAXPROCS. Each batch contains 100,000 synthetic 40-byte transactions from seed 42. Generation occurs outside the timed loop. Timing includes pipeline setup, processing, any result merge and the correctness check. It excludes network and storage operations.

| Path | P=1 | P=2 | P=4 |
|---|---:|---:|---:|
| Sequential | 180.38 | 181.87 | 179.32 |
| Single consumer, unbuffered | 11.68 | 11.23 | 11.00 |
| Capacity 1 | 15.48 | 14.64 | 14.35 |
| Capacity 16 | 31.13 | 30.58 | 29.61 |
| Capacity 128 | 32.25 | **36.57** | **37.94** |
| Capacity 1,024 | 41.28 | 30.12 | 34.74 |
| Capacity 8,192 | **41.38** | 20.37 | 18.93 |

At P=1, capacity 8,192 improved median throughput by only 0.24% over 1,024. The five-run ranges overlap. The larger buffer increased allocation from 49,200 to 335,920 bytes per batch. At P=4, capacity 128 delivered twice the throughput of 8,192 and allocated 5,424 bytes per batch. Start with 128 if a channel is required at P=2 or P=4.

### Worker scaling at capacity 128

| Workers | Pool P=1 | Pool P=2 | Pool P=4 | Fan-in P=1 | Fan-in P=2 | Fan-in P=4 |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 39.57 | 36.41 | 36.52 | 37.43 | 35.21 | 37.79 |
| 2 | 39.99 | 32.21 | 27.43 | 36.96 | 32.47 | 27.26 |
| 4 | 39.50 | 21.90 | 21.53 | 37.54 | 21.53 | 21.43 |
| 8 | 40.08 | 13.92 | 21.15 | 39.99 | 13.52 | 21.21 |
| 16 | 38.08 | 14.73 | 19.14 | 39.64 | 13.82 | 20.86 |

At P=4, moving from one to four workers reduced pool throughput by 41% and fan-in throughput by 43%. Both paths send each transaction through one shared channel. Each worker returns only one result per batch. The similar scaling of the two paths suggests a shared cost. These measurements cannot isolate scheduling, copying or contention.

The sequential loop took 5.50–5.58 ns per record with zero heap allocations. To test the cost of each handoff, keep P, worker count and input fixed. Send slices of 1, 16, 64 and 256 records per message. Include a final partial batch and repeat the ID check.

See [all 51 configurations](../../results/week-004/rerun/) for time per transaction, speedup, worker efficiency and allocations.

## What changed

[Meridian at 153ee5e](https://github.com/alessandrobessi/meridian/tree/153ee5edf37e4d8c995e997921e8cf8ea190ae1f) has three [pipeline implementations](../../internal/pipeline/). Run uses one consumer. RunPool assigns each worker a separate result slot. RunFanIn sends one partial result per worker, even when a worker receives no jobs.

```mermaid
flowchart TD
 P[Producer] --> J[Jobs channel]
 J --> A[Worker A]
 J --> B[Worker B]
 A --> R[Results channel]
 B --> R
 R --> M[Merge into one result]
 C[Coordinator] -. closes after both workers finish .-> R
```

The producer closes the jobs channel. Workers drain it and send their totals. The caller receives results while the coordinator waits. Waiting in the caller before receiving would block every worker on its final send.

## Work distribution and correctness

In [ten runs](../../results/week-004/worker-distribution.txt), four workers processed 100,000 transactions per run. Individual workers received 14,461 to 36,837 records. The median coefficient of variation was 16.74%. For each run, divide the population standard deviation of four counts by their mean of 25,000. Equal work distribution is unnecessary for correct totals.

A missing ID and a duplicate ID can cancel in the total. The existing producer test checks IDs before processing. The [additional check](../../scripts/check-ids.sh) records IDs directly after Result.Add in a temporary source copy. It checks IDs 1 through 10,000, including rejected transactions, and compares all five result fields with Process.

In a separate verification run on Linux AMD64 with Go 1.27.5, all three paths passed with capacities 0 and 128 across three repetitions under the race detector. Both multi-worker paths used four workers. This check covers the observed in-memory runs. It gives no guarantee across crashes or retries. The tracking lock is absent from benchmarks.

## Why the first concurrency results are invalid

The original [capacity](../../results/week-004/channel-capacity.txt), [pool](../../results/week-004/worker-pool.txt) and [fan-in](../../results/week-004/fan-in.txt) logs contain 240 measurements. Every row reports one billion iterations. Each subbenchmark executed one batch per invocation regardless of the requested iteration count. For example, 0.008230 ns/op corresponds to 8.23 ms divided by one billion. The same denominator hides allocations.

The corrected [benchmarks](../../internal/pipeline/benchmark_test.go) call b.Loop, b.SetBytes and b.ReportAllocs inside each subbenchmark. The worker pool merges its partial results inside the timed loop. All paths check the result against the same reference.

## Repeat the experiment

From the repository root on the original ARM64 VM, run `bash scripts/bench-week-004.sh`. The script requires Bash, Go, GNU sed and Python 3. It runs the ID and race checks, then tests 17 configurations at each of three GOMAXPROCS settings. Each configuration runs five times for a target of one second per repetition.

The script replaces the rerun files. Save any local changes before running it. It writes results/week-004/rerun/bench.txt and a Markdown table in the same directory. Compare speeds within each GOMAXPROCS setting. The single-consumer sweep isolates capacity. Both worker sweeps hold capacity at 128. A speedup above 1 means the pipeline processed a batch faster than the sequential reference. The best capacity for one consumer may differ from the best capacity for a pool.
