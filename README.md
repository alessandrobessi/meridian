# Meridian

Meridian is a Go project from BessiLabs that explores how to build a transaction dispatcher. The current implementation validates synthetic transactions in memory and aggregates purchases in a single sequential pass.

**[Engineering Report 001 · The cost of slice iteration in Go](reports/week-001/README.md)**  
How much time can a loop change save when all three implementations report zero heap allocations?

## Run the project

Use Go 1.27.5, Git and GNU Make. The current entry points are tests and benchmarks.

```bash
git clone https://github.com/alessandrobessi/meridian.git
cd meridian
make vet
make test
go test -v -count=1 -run '^TestProcessMillionTransactions$' ./internal/processor
```

The last command prints the results for one million records. With seed 42, the generator sets the version to zero on every 100th record. Expect **990,000 accepted records and 10,000 rejections**.

## How a batch flows through Meridian

```mermaid
flowchart TD
    A[Seeded generator] --> B[Validate each record]
    B -->|Invalid| C[Count rejection]
    B -->|Valid| D[Count acceptance]
    D -->|Purchase| E[Add amount in euro cents]
    D -->|Other type| F[Batch totals]
    E --> F
    C --> F
```

The [generator](internal/generator/) creates purchases, authorizations, refunds, reversals and balance inquiries. The [transaction package](internal/transaction/) defines the validation rules. The [processor](internal/processor/) returns five values for each batch. It counts all records, acceptances, rejections and accepted purchases, then reports the sum of accepted purchase amounts.

## Sequential benchmark

One operation validates and aggregates one million records already in memory. Each record occupies 40 bytes on the reference system. The timed loop excludes data generation, decoding, network traffic and storage.

| Loop | Median time per batch | Million records/s | Heap allocations/op |
| --- | ---: | ---: | ---: |
| Value · reference | 4.789 ms | 208.83 | 0 |
| Index | 4.310 ms | 232.02 | 0 |
| Pointer | 4.579 ms | 218.39 | 0 |

Index iteration took **10.0% less time per batch** than value iteration. These medians come from five measurements per variant on an Apple M4 running Ubuntu ARM64 in Multipass, with Go 1.27.5 and `GOMAXPROCS=1`. The variants ran in a fixed order. Meridian keeps the value loop as its reference while we investigate whether the difference persists across run orders.

[Raw measurements](results/week-001/benchmark.txt) · [Environment](results/week-001/environment.txt) · [Method and limitations](reports/week-001/README.md)

### Repeat the experiment

Run the following command to keep the archived results intact.

```bash
go test -run='^$' -bench='^BenchmarkProcess' -benchmem \
  -benchtime=3s -count=5 -cpu=1 ./internal/processor
```

The equivalent `make bench` target requires Bash and **overwrites** `results/week-001/benchmark.txt`.

## Next experiment

The [Meridian Binary Protocol v1](docs/protocol/v1.md) defines a 40-byte record with a 4-byte length prefix. The in-memory field order differs from the wire format. The next experiment will encode fields in protocol order and compare fresh allocations with reusable buffers. Round-trip tests will check that decoding restores the original values.

[Design decision 0001 · Fixed-size binary records](docs/decisions/0001-binary-records.md)

Later experiments will cover bounded worker queues, TCP framing, persistence and replication.

## Data policy

Use synthetic data only. Keep production messages, client code and credentials out of the repository.

**Alessandro Bessi · BessiLabs**
