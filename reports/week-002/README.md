# The cost of serialization in Go

**Alessandro Bessi · BessiLabs · Meridian Engineering Report 002 · 24 December 2026**

How much does it cost to turn a transaction into bytes? I got the clearest answer by keeping the encoder fixed and changing when I allocated its output buffer.

For 1,000 transactions, **reusing a buffer cut median batch time from 16.725 µs to 7.147 µs**. That is a 2.34× increase in throughput. Most of the time saving came from reserving enough space for the batch up front.

At the receiving end, Meridian decoded, validated and aggregated **94.21 million frames per second** in memory. The processor reported zero heap allocations per batch. These measurements exclude network transport and storage.

## One encoder, three buffer lifetimes

The [MBP v1 format](../../docs/protocol/v1.md) adds a four-byte length prefix to a 40-byte record. Each run of this experiment used the same 1,000 synthetic transactions and produced 44,000 bytes. I called the same [AppendEncode function](../../internal/protocol/buffer.go) in each loop. Only the initial state of the destination changed.

| Destination at the start of each batch | Median µs/batch | Million frames/s | B/op | Allocations/op |
| --- | ---: | ---: | ---: | ---: |
| Empty slice, grow on demand | 16.725 | 59.79 | 210,320 | 18 |
| New slice with room for 1,000 frames | 8.766 | 114.08 | 49,152 | 1 |
| Existing slice reset to zero length | 7.147 | 139.92 | 0 | 0 |

Preallocation saved 7.959 µs per batch. Moving that allocation outside the timed loop saved another 1.619 µs. The growing slice allocated 4.78 times the final output size over the course of a batch. This figure measures cumulative heap allocation. It cannot tell us how much memory was live at the same time.

**My choice for a synchronous batch writer is a reusable buffer.** Resetting the length lets the next batch overwrite the same bytes. If another goroutine still reads the previous batch, the writer must wait, transfer ownership or use a different buffer.

## Does a fresh frame always require a heap allocation?

I expected the standalone encoder to report one allocation. All five single-record benchmarks reported **0 B/op and 0 allocs/op**.

| Operation | Median ns/op | What the caller does |
| --- | ---: | --- |
| Encode | 4.925 | Discards the returned slice |
| EncodeInto | 3.784 | Supplies 44 writable bytes |
| AppendEncode | 6.536 | Resets a slice with spare capacity |
| Decode | 6.400 | Reads a prepared frame and checks the error |
| Round trip | 10.150 | Encodes into a buffer, decodes and checks the final value |

The [benchmark](../../internal/protocol/codec_benchmark_test.go) gives the compiler no reason to preserve the returned slice beyond the call. The counters alone cannot identify where the compiler placed the backing array. To test the cost of retaining a frame, I would add a second benchmark that stores the result in a package-level slice and compare compiler diagnostics.

## How cost changes with batch size

I used EncodeInto to write each transaction to a separate 44-byte region of a preallocated destination. The input and output buffers stayed in place across iterations. The benchmark checked the first and last frames after timing.

| Records | Input + output | Median ns/record | Million records/s | CV |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 84 B | 5.423 | 184.40 | 6.67% |
| 100 | 8.4 kB | 6.979 | 143.29 | 11.08% |
| 1,000 | 84 kB | 6.437 | 155.35 | 0.36% |
| 10,000 | 840 kB | 6.816 | 146.72 | 1.63% |
| 100,000 | 8.4 MB | 7.513 | 133.11 | 5.97% |
| 1,000,000 | 84 MB | 7.196 | 138.96 | 11.39% |

The cost did not rise steadily with dataset size. The million-record batch had a lower median cost per record than the 100,000-record batch, but it also had the greatest variation. These five measurements per size do not establish a cache threshold. The one-record case includes the dataset loop and offset calculation, which differ from the standalone EncodeInto benchmark.

## Processing one million frames

I compared four ways to reach the same aggregate. The [frame processor](../../internal/processor/frames.go) decodes one record at a time and immediately updates the result. This avoids creating a second 40 MB slice of decoded transactions. A malformed frame invalidates the batch. A transaction that fails business validation increments the rejection count and processing continues.

| Input and loop | Median ms/batch | Million records/s | CV |
| --- | ---: | ---: | ---: |
| Structs by value | 5.897 | 169.59 | 1.15% |
| Structs by index | 4.294 | 232.91 | 12.80% |
| Structs by pointer | 4.715 | 212.10 | 9.33% |
| Binary frames | 10.615 | 94.21 | 2.91% |

All four reported zero heap allocations per operation. The [integrated benchmark](../../internal/processor/frames_benchmark_test.go) prepares the input before timing and checks the final aggregate against Process afterward.

The value loop provides the closest comparison because it shares the same aggregation method with ProcessFrames. The frame path took an extra **4.718 ms per million records**. This difference includes frame slicing, structural checks, decoding and the larger input. It cannot isolate decoding alone. The index and pointer variants still contain their own aggregation logic, so this table also differs from the controlled loop comparison in [Report 001](../week-001/README.md).

## Method and reproduction

I used the Linux ARM64 lab on an Apple M4 with Multipass. The archived logs confirm the guest architecture. They omit a separate Week 002 environment snapshot, so the exact compiler build and host load cannot be verified from these logs alone.

The four logs contain 90 measurements across 18 cases. I used the median of five reported ns/op values per case. Throughput equals records per operation divided by median seconds per operation. CV is the sample standard deviation divided by the mean, expressed as a percentage. All sizes use decimal units. The runs used one Go execution slot and a fixed benchmark order. Repeated inputs and host scheduling can affect the results.

Run from a fresh checkout of the [published snapshot](https://github.com/alessandrobessi/meridian/tree/821501d01bf910346f4776a5e4b18f2640cb0052) with Go 1.27.5. The commands print new results and preserve the original logs.

```bash
git clone https://github.com/alessandrobessi/meridian.git
cd meridian
git checkout --detach 821501d01bf910346f4776a5e4b18f2640cb0052
go test -count=1 ./...
go test -run='^$' -bench='^BenchmarkAppendBatch' -benchmem -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^Benchmark(Encode|EncodeInto|AppendEncode|Decode|RoundTrip)$' \
  -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^BenchmarkEncodeDataset$' \
  -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^BenchmarkProcess(Value|Index|Pointer|Frames)$' \
  -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/processor
```

**Raw results** · [Buffer reuse](../../results/week-002/buffer-reuse.txt) · [Single frames](../../results/week-002/codec.txt) · [Dataset sizes](../../results/week-002/dataset.txt) · [Integrated processing](../../results/week-002/integrated.txt)
