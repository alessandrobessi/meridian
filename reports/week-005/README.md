# 005 · When does a counter need to be shared?

[Engineering questions](questions.md) · [All 93 configurations](measurements.md) · [Raw logs](../../results/week-005/) · [Benchmark source](../../internal/metrics/benchmark_test.go)

**Decision for Meridian.** Keep totals local to each worker when the caller needs only a batch result. Use an atomic counter for one live total. Protect a group of related fields with one mutex when readers need a consistent snapshot.

This distinction matters even for a single integer. The unsafe counter once produced the correct total while the race detector reported conflicting accesses. A different implementation lost 162,247 increments even though each access was atomic.

## Two failures require two checks

### A correct answer with a data race

Four workers each incremented an ordinary counter 100,000 times. Of [30 trials](../../results/week-005/lost-updates.txt), 15 returned exactly 400,000. The minimum was 119,802. In the [single-slot race run](../../results/week-005/race-single-cpu.txt), the final count was correct and the detector still reported a race. The [four-slot run](../../results/week-005/race-detector.txt) returned 343,652.

Waiting orders the final read after the workers finish. It leaves the workers free to interfere with each other. A shared mutex adds the missing order.

```mermaid
flowchart TD
 A[Worker A writes under lock] --> U[Worker A unlocks]
 U -->|synchronizes before| L[Worker B locks the same mutex]
 L --> B[Worker B reads and updates]
 B --> D[Worker B returns]
 U --> C[Worker A returns]
 C --> W[Wait returns]
 D --> W
 W --> R[Caller reads total]
```

The diagram shows one possible lock order. Each worker returns before the wait completes. Only the lock orders the two critical sections in this example.

### Atomic operations with a lost update

An early reset used Load followed by Store(0). In one development run, the collector received 637,753 of 800,000 increments. The loss was 20.28%. This observation comes from the development test output, separate from the benchmark logs.

| Step | Collector | Worker | Counter |
|---|---|---|---:|
| 1 | Reads 100 | | 100 |
| 2 | | Adds one | 101 |
| 3 | Stores zero and reports 100 | | 0 |

[Reset now uses Swap(0)](../../internal/metrics/atomic_counter.go). Each increment falls on one side of that operation. The [concurrent reset test](../../internal/metrics/atomic_counter_test.go) sums every collection and a final reset after all writers return. The sum must equal 800,000. The race detector checks memory access. The test checks conservation of increments.

## What did synchronization cost?

The [Linux ARM64 run](../../results/week-005/synchronization.txt) contains 465 measurements. Each cell below gives median batch time divided by 100,000, in **ns per increment**. Each configuration ran five times. P denotes GOMAXPROCS. The table holds P at four.

| Strategy | 1 worker | 2 | 4 | 8 | 16 |
|---|---:|---:|---:|---:|---:|
| Worker-local | 0.301 | 0.286 | 0.259 | 0.234 | 0.231 |
| Atomic | 1.869 | 3.479 | 5.554 | 5.893 | 6.139 |
| Mutex | 3.821 | 17.510 | 43.754 | 57.739 | 60.741 |
| Channel, capacity 0 | 83.263 | 79.394 | 101.678 | 130.810 | 125.136 |
| Channel, capacity 128 | 18.958 | 23.938 | 32.786 | 33.265 | 33.756 |
| Channel, capacity 1,024 | 20.944 | 33.801 | 34.415 | 34.618 | 35.466 |

The sequential reference used one ordinary counter and took 0.256 ns per increment at P=4. It has no concurrent writers. Worker-local results become visible only after aggregation. Both are useful baselines for a tight arithmetic loop. These figures measure elapsed time per unit of aggregate work, not the latency of a live metrics request.

### What changes when more workers run simultaneously?

| Four workers, ns per increment | P=1 | P=2 | P=4 |
|---|---:|---:|---:|
| Worker-local | 0.258 | 0.218 | 0.259 |
| Atomic | 1.747 | 3.325 | 5.554 |
| Mutex | 3.809 | 31.635 | 43.754 |
| Channel, capacity 128 | 17.859 | 46.285 | 32.786 |

- **Atomic won all 15 matched comparisons with the mutex.** At four workers and P=4, the mutex batch took 7.88 times as long. Even atomic throughput fell from 535 to 180 million increments/s as workers increased from one to four at P=4.
- **The buffered channel beat the mutex in some runs.** At four workers and P=4, capacity 128 took 3.279 ms per batch against 4.375 ms for the mutex. At P=2 the ranking reversed. At P=4 the buffered channel still took 5.90 times as long as atomic.
- **Local aggregation scaled best within the P=4 sweep.** Sixteen workers took about 23% less time than one. The total work stayed fixed. The benchmark includes startup and merging. The result gives no reason to create 16 goroutines solely to count events.
- **More queue space can cost more without saving time.** At four workers and P=4, increasing capacity from 128 to 1,024 increased allocated bytes per batch from 2,890 to 19,017. Median batch time increased from 3.279 to 3.441 ms.

## Scope and verification

The 31 cases per P comprise one sequential reference, five worker counts for each of mutex, atomic and local aggregation, and fifteen channel cases. The timer includes setup, worker completion, the final check and channel shutdown where applicable. Only one channel query occurs per batch. Read-heavy workloads and frequent resets need separate tests.

The [layout test](../../results/week-005/counter-layout.txt) measured 8 bytes for the atomic counter and 16 for the mutex counter. These sizes exclude goroutine and channel storage. The [full table](measurements.md) reports allocations for the entire batch.

A separate Go 1.27.5 Linux AMD64 check passed go vet and the standard race suite. An ARM64 cross-build retained the local increment and loop branch. The measurements do not identify how much time went to cache coherence, scheduling or blocking. A useful next experiment would compare periodic local flushes with per-event atomics while recording the maximum delay before a metric becomes visible.

## Reproduce

Run from the repository root at [8d64e05](https://github.com/alessandrobessi/meridian/tree/8d64e059b5e40219457560f3f514a9bf7b1cf1e1).

```bash
go vet ./...
go test -race ./...
go test -run='^$' -bench='^Benchmark' -benchmem -benchtime=1s -count=5 -cpu=1,2,4 -timeout=30m ./internal/metrics
```

Run the intentional race separately. Expect a race diagnostic and a failing exit status.

```bash
go test -race -tags=racedemo -run='^TestUnsafeCounterConcurrent$' -cpu=1,4 -count=1 ./internal/metrics
```
