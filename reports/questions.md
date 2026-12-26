# Meridian engineering questions

Each chapter pairs a design decision with a failure case or a measurement. Read the questions first. Then use the linked code, lab reports and raw data to check the answers.

| Week | Chapter | Questions |
|---|---|---:|
| 001 | [Transaction layout, validation and measurement](week-001/questions.md) | 15 |
| 002 | [Binary frames and buffer ownership](week-002/questions.md) | 16 |
| 003 | [Stream boundaries, error handling and fuzzing](week-003/questions.md) | 15 |
| 004 | [Channel ownership, deadlocks and throughput](week-004/questions.md) | 19 |
| 005 | [Shared counters and the Go memory model](week-005/questions.md) | 22 |

## How to read the numbers

The measurements describe the Linux ARM64 lab. Batch sizes and timed operations differ by week. Compare variants within one experiment. The Week 004 analysis uses the corrected rerun. Each chapter includes a command to repeat one check.

## A question that connects the first five weeks

**Who can change the bytes while another component still needs them?** A transaction value contains independent scalar fields. An encoded slice can share storage. A stream reader overwrites its scratch buffer on every read. A channel carrying a slice passes that storage to another goroutine by reference. A counter needs a rule for who may update it and when a reader can observe those updates. For each boundary, identify the last reader before reusing the memory.
