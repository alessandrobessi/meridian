# The cost of slice iteration in Go

**Alessandro Bessi · BessiLabs · Meridian Engineering Report 001 · 23 December 2026**

How much time can a change to a loop save when the processor already reports zero heap allocations?

I measured three ways to traverse one million synthetic transactions on Linux ARM64. **Index iteration reduced the median batch time from 4.789 ms to 4.310 ms**, a saving of 0.479 ms per million records. That corresponds to 11.1% higher throughput. All three variants reported 0 B/op and 0 allocs/op.

## What I measured

Meridian validates each record, counts accepted and rejected transactions, and sums the amounts of accepted purchases in euro cents. A failed validation skips the rest of that record. Each implementation makes one sequential pass and returns the same five statistics.

| Variant | Loop | How the processor reads a record |
| --- | --- | --- |
| Value | `for _, tx := range txs` | Uses the iteration variable |
| Index | `for i := range txs` | Reads fields through `txs[i]` |
| Pointer | `for i := range txs` | Assigns `tx := &txs[i]` and reads through the pointer |

All three call the same value-receiver method, `Validate()`. The pointer variant changes how the loop accesses a record. The method signature stays fixed.

I used seed 42 to generate the same sequence for each benchmark. Every 100th record has an invalid version. This gives 990,000 valid records and 10,000 deliberate rejections. Each record occupies 40 bytes in memory, so a batch contains 40 MB of input.

The generator runs before the timed loop. Each timed operation processes the entire batch in memory. The measurement excludes network I/O, binary decoding, persistence and data generation.

## Results

Each column contains five measurements in execution order. Each measurement is Go’s average time per batch over many iterations.

| Run | Value (ms) | Index (ms) | Pointer (ms) |
| ---: | ---: | ---: | ---: |
| 1 | 4.612 | 4.340 | 4.298 |
| 2 | 4.798 | 4.327 | 4.579 |
| 3 | 4.842 | 4.282 | 4.336 |
| 4 | 4.629 | 4.310 | 4.579 |
| 5 | 4.789 | 4.284 | 4.652 |
| **Median** | **4.789** | **4.310** | **4.579** |
| Mean | 4.734 | 4.309 | 4.489 |
| Sample standard deviation | 0.106 | 0.026 | 0.160 |
| Coefficient of variation | 2.23% | 0.60% | 3.57% |

The slowest index measurement finished 0.272 ms before the fastest value measurement. The pointer results tell a different story. Two measurements fell within the index range. The other three took at least 4.579 ms. Five measurements give limited evidence about the cause of this variation.

| Derived from median batch time | Value | Index | Pointer |
| --- | ---: | ---: | ---: |
| Average cost per record (ns) | 4.789 | 4.310 | 4.579 |
| Throughput (million records/s) | 208.83 | **232.02** | 218.39 |
| Logical input rate (GB/s) | 8.35 | 9.28 | 8.74 |
| Throughput relative to value | 1.000× | 1.111× | 1.046× |

I calculated each rate from the unrounded median. For example, the index loop processed 1,000,000 records in 0.004309887 seconds. Dividing the record count by that duration gives 232.02 million records per second. Dividing the duration by the record count gives an average cost of 4.31 ns. Individual request latency and physical memory traffic require separate measurements.

## Interpretation and decision

The allocation counters alone cannot explain the timing difference. Go assigns a transaction value to the range variable in the first loop. The compiler determines which copies survive in machine code. These results do not establish how many bytes the CPU copied.

I will keep the value loop as the reference and use the index loop as the candidate for the next experiment. Go ran all five value measurements first, then index, then pointer. Host scheduling or changes in CPU frequency could therefore affect the comparison. The repeated input and regular rejection pattern also limit how well this result generalizes to live traffic.

For the next run, I will rotate the order of the three variants across rounds and keep the input fixed. If the advantage persists, I will compare the generated ARM64 instructions. A separate experiment can vary rejection positions while keeping the count at 10,000.

## Reproduction

The host was an Apple M4 Mac. The Multipass guest ran Ubuntu 24.04.5 LTS with kernel 6.8.0-155-generic, four virtual CPUs and 3.8 GiB of visible RAM. I used Go 1.27.5 for linux/arm64 with GOARM64=v8.0. The benchmark used GOMAXPROCS=1. The VM could still schedule the work on different physical cores.

The [environment log](../../results/week-001/environment.txt) records `de65c76` with uncommitted benchmark files. The commands below use the [published snapshot](https://github.com/alessandrobessi/meridian/tree/3656a3044d2038207d7154084e96f86fc93eff48) that includes the benchmarks. The original log alone cannot identify the exact working tree.

Run these commands in a fresh directory. The first test checks the three implementations for equivalent results. The benchmark command skips ordinary tests.

```bash
git clone https://github.com/alessandrobessi/meridian.git
cd meridian
git checkout --detach 3656a3044d2038207d7154084e96f86fc93eff48
go test -count=1 -run '^TestProcessorEquivalence$' -v ./internal/processor
go test -run='^$' -bench='^BenchmarkProcess' -benchmem \
  -benchtime=3s -count=5 -cpu=1 ./internal/processor
```

[Raw measurements](../../results/week-001/benchmark.txt) · [Value benchmark](../../internal/processor/benchmark_test.go) · [Index and pointer implementations](../../internal/processor/variants_test.go) · [Correctness tests](../../internal/processor/processor_test.go)
