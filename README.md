# Meridian

Meridian is a Go transaction dispatcher under development at BessiLabs. It processes synthetic transactions from Go structs or binary frames, validates each record and sums accepted purchases in euro cents.

**[Report 005 · When does a counter need to be shared?](reports/week-005/README.md)**

At four workers and GOMAXPROCS=4, a shared atomic counter took 5.55 ns per increment and a mutex took 43.75 ns. Worker-local counters publish only a final result. [Compare all 93 configurations](reports/week-005/measurements.md) or browse the [engineering Q&A](reports/questions.md).

## Run the tests

Use Git, Go 1.27.5 and GNU Make. Tests and benchmarks are the current entry points.

```bash
git clone https://github.com/alessandrobessi/meridian.git
cd meridian
make vet
make test
go test -v -count=1 -run '^TestProcessMillionTransactions$' ./internal/processor
go test -v -count=1 -run '^TestProcessFrames' ./internal/processor
```

The [generator](internal/generator/) uses seed 42 for the reference workload. It sets the version to zero on every 100th transaction. A million-record batch should produce 990,000 accepted records and 10,000 rejections.

## Processing model

```mermaid
flowchart TD
    A[Go structs] --> B[Process]
    C[Binary frames] --> D[ProcessFrames]
    D --> E{Frame structure valid?}
    E -->|No| F[Return error and empty result]
    E -->|Yes| G[Decode record]
    G --> H[Validate transaction]
    B --> H
    H -->|Invalid| I[Count rejection and continue]
    H -->|Valid| J[Count acceptance and sum purchases]
```

The [processor](internal/processor/) reads each input once. Both paths share the same [validation rules](internal/transaction/) and aggregation method. The result contains total, accepted, rejected and purchase counts plus the accepted purchase amount.

## Concurrent processing

The [pipeline](internal/pipeline/) sends transactions through a bounded channel. RunPool returns one result per worker. RunFanIn merges partial results as workers finish. Run `bash scripts/check-ids.sh` to check 10,000 IDs under the race detector. Run `bash scripts/bench-week-004.sh` to repeat the checks and generate a comparison table with Python 3.

## Binary protocol

[MBP v1](docs/protocol/v1.md) uses a four-byte big-endian length prefix followed by a 40-byte payload. The prefix contains 40. The [codec](internal/protocol/) writes fields in protocol order, independently of their order in memory.

| Function | Use it when |
| --- | --- |
| `Encode(tx)` | The caller needs an independent frame. |
| `EncodeInto(dst, tx)` | The caller supplies at least 44 writable bytes. |
| `AppendEncode(dst, tx)` | The caller builds a batch and keeps the returned slice. |
| `Decode(frame)` | The caller has exactly one complete frame. |
| `ProcessFrames(data)` | The caller has a contiguous batch of complete frames. |

Reuse a buffer only after all readers have finished with its contents. See [ADR 0001](docs/decisions/0001-binary-records.md) for the fixed-size design.

## Reading a stream

| Input | API | Caller responsibility |
| --- | --- | --- |
| Bytes already in memory | `ParseFrame(data)` | Advance by the returned byte count. Preserve an incomplete frame until more bytes arrive. |
| Occasional reads | `ReadFrame(r)` | Supply an io.Reader and handle truncation. |
| Repeated reads | `NewFrameReader(r)` | Use one instance per stream. Serialize calls to its ReadFrame method. |

A clean end of stream returns io.EOF. If the stream ends partway through a frame, use errors.Is to check for io.ErrUnexpectedEOF. The reusable reader wraps failures in FrameError. Use errors.As to retrieve the starting byte offset. Stop after a malformed frame because the reader may already have consumed its prefix.

The [codec fuzz tests](internal/protocol/codec_fuzz_test.go) check round trips, encoder agreement and consecutive frames. Run the seed cases with `go test -run '^Fuzz' ./internal/protocol`.

## Reproduce the benchmarks

Run these commands from the repository root to preserve the archived results.

```bash
go test -run='^$' -bench='^Benchmark(ReadFrame|FrameReader)$' -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^BenchmarkAppendBatch' -benchmem -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^BenchmarkProcessFrames$' -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/processor
```

The existing `make bench` target overwrites `results/week-001/benchmark.txt`.

## Engineering reports

| Report | Finding | Measurements |
| --- | --- | --- |
| [001 · The cost of slice iteration in Go](reports/week-001/README.md) | Index iteration cut median batch time by 10.0% relative to value iteration in the first experiment. | [Week 001](results/week-001/) |
| [002 · The cost of serialization in Go](reports/week-002/README.md) | Buffer reuse cut median encoding time from 16.725 to 7.147 µs per 1,000 frames. | [Week 002](results/week-002/) |
| [003 · From bytes to messages in Go](reports/week-003/README.md) | The reusable reader eliminated the measured per-frame heap allocation. Three codec fuzz runs passed across 95,646,421 executions. | [Week 003](results/week-003/) |
| [004 · Measuring a Go worker pool](reports/week-004/README.md) | Sequential processing led all 48 channel configurations. | [Week 004](results/week-004/rerun/) |
| [005 · Shared counters](reports/week-005/README.md) | Atomic updates beat the mutex in all 15 matched configurations. A separate reset test exposed lost updates. | [Week 005](results/week-005/) |

These measurements cover in-memory operations on Linux ARM64. They exclude network transport and persistent storage.

## Next steps

Test whether sending batches through a channel reduces the cost per transaction. Later work will cover TCP transport, persistence and replication.

Use synthetic data only. Keep production messages, client code and credentials out of this repository.

**Alessandro Bessi · BessiLabs**
