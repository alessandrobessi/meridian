# 004 · Channel ownership, deadlocks and throughput

[All questions](../questions.md) · [Lab report](README.md) · [Measurements](../../results/week-004/)

## 1. Who owns each channel in the fan-in pipeline?

The producer closes jobs after its last send. Each worker drains jobs and sends one local result. A coordinator waits for every worker to return and closes results. The caller receives while that wait is in progress. This ordering prevents a send after close.

```mermaid
flowchart TD
    P[Producer closes jobs] --> A[Worker A sends result]
    P --> B[Worker B sends result]
    A --> R[Caller receives and merges]
    B --> R
    A --> W[Both workers return]
    B --> W
    W --> C[Coordinator closes results]
    C --> D[Caller finishes range]
    R --> D
```

Workers may finish in either order. The caller must be ready to receive before either send can complete.

## 2. Why did the first implementation deadlock even with empty input?

The producer closes jobs immediately. Each worker still sends a zero result. An unbuffered send needs a receiver. If the caller waits for the workers before receiving, each side waits for the other. Empty input removes the work but preserves the final communication.

## 3. Why did defer close(results) create a second deadlock?

The deferred close runs when the function returns. The caller cannot return until its range loop observes closure. A buffer large enough for every worker can let all sends complete, but the loop still waits after draining the last result.

## 4. Could we receive exactly one result per worker instead?

Yes, if every launched worker always sends exactly once. Receive that many values before waiting. A future early return could leave the caller waiting forever. Closing after all senders finish also supports workers that produce zero or many results.

## 5. Why was a shared results slice safe in RunPool?

Each worker writes a distinct preallocated element once. No worker changes the slice length or appends. The caller reads after Wait returns. Those constraints separate writes and order the later reads. A shared `total++` inside the workers would violate the first constraint.

## 6. Why can the producer stay outside the worker WaitGroup?

Each consumer ranges until jobs closes and drains. Completion of every consumer therefore implies that the producer has finished sending. If consumers gain an early exit, this argument fails. Add a cancellation path that can unblock a producer stuck on send.

## 7. How did min(1, workers) break the pool?

It reduced every positive request to one worker. Zero could leave the producer blocked after the buffer filled. A negative length could panic during allocation. The lower bound is `max(1, workers)`. Test both the returned slice length and the totals.

## 8. How does channel capacity control backpressure?

With capacity zero a sender needs a receiver for each transfer. A buffer of 128 lets the producer queue up to 128 waiting values. When the queue fills, the next send waits. This absorbs bursts. It cannot increase the long-run service rate of a saturated consumer.

## 9. Why can results be deterministic when worker counts vary?

Each partial result contains sums and counts. Integer addition is associative and commutative for these in-range values. Reordering the partial results preserves the aggregate. In ten runs, individual workers handled 14,461 to 36,837 records. Ordering would matter for operations such as selecting the first failure.

## 10. Why does a correct total fail to prove exactly-once processing?

Suppose two accepted purchases both cost 500 cents. Drop ID 7 and process ID 8 twice. All five result fields still match. The [ID check](../../scripts/check-ids.sh) records each ID after Add and verifies every count from 1 through 10,000. Its scope is one in-memory run. Retries after a crash require additional guarantees.

## 11. Why did the benchmark report 0.008230 ns for a batch?

One invocation processed a single batch while Go divided elapsed time by a requested billion iterations. An 8.23 ms duration became 0.008230 ns/op. The same denominator rounded allocation averages to zero. Each child benchmark needs its own timed loop and byte count.

## 12. How should we compare all four architectures fairly?

Use identical seeded input and compute the reference before timing. Include channel construction, worker startup, processing and the final merge in each timed operation. Compare at the same GOMAXPROCS. The [corrected run](../../results/week-004/rerun/) has five repetitions of 51 configurations. Only those data support the comparisons below.

## 13. How expensive was sending one transaction at a time?

At GOMAXPROCS=1 the direct loop reached 180.38 million records/s. The best single-consumer pipeline reached 41.38 million/s. The difference is about 18.6 ns per record across the whole pipeline. Calling that the cost of a channel send would also charge it for receiving, scheduling and setup.

## 14. Why did more workers reduce throughput?

At GOMAXPROCS=4 the pool fell from 36.52 million records/s with one worker to 21.53 million with four. All workers compete for one jobs channel. Validation takes about 5.5 ns in the direct loop. Coordination can dominate such small tasks. A trace or blocking profile would help separate the causes.

## 15. Why might a larger buffer hurt performance?

At GOMAXPROCS=4, capacity 128 delivered 37.94 million records/s and capacity 8,192 delivered 18.93 million/s. The larger queue needs more allocation and touches more memory. It also changes when the producer blocks. The data establish the slowdown. They do not identify a single hardware cause.

## 16. Does a higher GOMAXPROCS setting guarantee more useful work?

It raises the limit on simultaneous execution of Go code. A single sequential loop still uses one execution path. More parallel execution can increase contention. At capacity 8,192, raising the setting from one to four reduced throughput from 41.38 to 18.93 million records/s.

## 17. What changes if we send batches of 100?

For 100,000 transactions the job count falls to 1,000. Each handoff carries a slice descriptor. Workers must finish before the producer reuses the storage. Test 100,003 records to expose a lost tail. Measure latency as well as throughput because the first record may wait for a batch to fill.

## 18. When might workers pay for themselves?

For 100 µs of independent CPU work, four execution slots could ideally handle 40,000 records/s before overhead. For a 5 ms network wait, 100 requests in flight could ideally sustain 20,000 requests/s. Bound concurrency by downstream capacity and latency targets. Measure queue time, timeouts and tail latency before raising the limit.

## 19. How would we find the break-even point?

Keep the seed, CPU setting, queue size and batch size fixed. Increase a deterministic computation per record and consume its output. Compare the same work in the sequential and worker paths. Repeat around the first stable crossover. Sleeping models waiting and would answer a different question.

## Reproduce the experiment

Run from the repository root.

```bash
go test -race -count=1 ./internal/pipeline
bash scripts/check-ids.sh
go test -run='^$' -bench='^BenchmarkChannelCapacity$' -benchmem -count=5 -cpu=1,2,4 ./internal/pipeline
```
