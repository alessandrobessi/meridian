# ADR 0001 — Fixed-size binary records

**Accepted · 2026-12-23**

## Context

Meridian needs reproducible synthetic inputs for experiments with encoding, memory allocation, and concurrency.

## Decision

Use a versioned 40-byte record with a 4-byte length prefix. Keep the in-memory transaction independent of the wire format. Measure validation separately from encoding and decoding.

## Consequences

The fixed size makes buffer requirements predictable. The prefix lets a receiver check the frame size before reading the body. A new field requires a new protocol version or a separate extension design.

JSON remains useful for examples. ISO 8583 interoperability is outside the scope of this experiment.
