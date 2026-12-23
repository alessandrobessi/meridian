# Meridian

Meridian is a transaction dispatcher under development in Go. This repository contains the design, experiments, and measurements for the BessiLabs systems engineering project.

**Status** · Design stage. The first milestone is a sequential reference implementation. No benchmark results are available yet.

## First experiment

How long does one worker take to validate one million transactions and sum the accepted purchases?

1. Generate one million synthetic records with seed 42 and sequential IDs from 1 to 1,000,000.
2. Start with valid records. Set the version to zero on every 100th record.
3. Before timing, compute the expected purchase total independently from the generated data.
4. Time one sequential pass over the in-memory records. Exclude generation, decoding, and logging.
5. Check for 990,000 accepted records, 10,000 rejected records, and the expected purchase total.

One benchmark operation processes the entire batch. Record five measurements of ns/op, B/op, and allocs/op. Keep the raw output with the commit ID, Go version, Linux kernel, CPU, and VM configuration.

## Planned workflow

The first implementation will add two Make targets. `make test` will check correctness. `make bench` will run the five measurements. The initial reference environment is Ubuntu on Linux ARM64 with Go 1.27.5.

## Design

- [Meridian Binary Protocol v1](docs/protocol/v1.md)
- [ADR 0001 — Fixed-size binary records](docs/decisions/0001-binary-records.md)

## Roadmap

| Milestone | Question |
| --- | --- |
| Sequential processor | What is the cost of processing one batch? |
| Binary codec | How does buffer reuse affect allocations? |
| Bounded worker pool | How does queue capacity affect latency under load? |
| TCP transport | How should the receiver handle partial frames? |
| Persistence and replication | What happens when a worker or node fails? |

All input is synthetic. Keep production messages, client code, and credentials out of this repository.
