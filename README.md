# Meridian

Meridian is a Go transaction dispatcher under development at BessiLabs. It processes synthetic transactions from Go structs or binary frames, validates each record and sums accepted purchases in euro cents.

**[Report 002 · The cost of serialization in Go](reports/week-002/README.md)**  
Reusing the output buffer increased encoding throughput by **2.34×** for batches of 1,000 records. The receiving path processed **94.21 million frames/s** in memory, including decoding, validation and aggregation.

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

## Reproduce the benchmarks

Run these commands from the repository root to preserve the archived results.

```bash
go test -run='^$' -bench='^BenchmarkAppendBatch' -benchmem -count=5 -cpu=1 ./internal/protocol
go test -run='^$' -bench='^BenchmarkProcessFrames$' -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/processor
```

The existing `make bench` target overwrites `results/week-001/benchmark.txt`.

## Engineering reports

| Report | Finding | Measurements |
| --- | --- | --- |
| [001 · The cost of slice iteration in Go](reports/week-001/README.md) | Index iteration cut median batch time by 10.0% relative to value iteration in the first experiment. | [Week 001](results/week-001/) |
| [002 · The cost of serialization in Go](reports/week-002/README.md) | Buffer reuse cut median encoding time from 16.725 to 7.147 µs per 1,000 frames. | [Week 002](results/week-002/) |

These measurements cover in-memory operations on Linux ARM64. They exclude network transport and persistent storage.

## Next steps

The next experiment will test how a stream parser handles incomplete frames, invalid lengths and multiple messages per read. Later work will cover bounded worker queues, TCP transport, persistence and replication.

Use synthetic data only. Keep production messages, client code and credentials out of this repository.

**Alessandro Bessi · BessiLabs**
