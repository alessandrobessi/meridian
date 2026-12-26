# 005 · Shared counters and the Go memory model

[All questions](../questions.md) · [Lab report](README.md) · [Measurements](measurements.md)

## 1. Why did Wait allow lost updates?

Wait orders the final read after worker completion. Two workers can still read 100 and both write 101 before either returns. Waiting longer cannot recover the missing increment. Protect the update itself or assign each worker a separate value.

## 2. Can a counter return 400,000 and still have a data race?

Yes. The [single-slot run](../../results/week-005/race-single-cpu.txt) did exactly that. A correct count describes the observed outcome. A data race concerns conflicting accesses without the required synchronization. The scheduler can happen to run each worker to completion.

## 3. Why can the detector report a race with GOMAXPROCS=1?

One execution slot limits simultaneous execution of Go code. Scheduling one goroutine after another creates no synchronization guarantee between their counter accesses. The detector tracks ordering between operations. It can identify a missing ordering even when the instructions execute at different times.

## 4. What does happens-before mean for this counter?

Suppose A writes the counter and unlocks its mutex. B later acquires that mutex and reads the counter. Program order and the unlock-to-lock synchronization edge order A’s write before B’s read. See the [diagram](README.md). Removing the reader’s lock removes that edge.

## 5. Why lock Value if it only reads?

A read conflicts with a concurrent write to the same location. Writers holding a mutex cannot protect a reader that ignores it. Use the same mutex for every access or use atomic operations consistently for that field.

## 6. Can Inc lock and then call a locking Add?

A Go mutex is nonrecursive. The second Lock waits for an unlock that the current call cannot reach. Let Inc call Add(1) without acquiring the outer lock, or give each public method one critical section.

## 7. Why use pointer receivers for a mutex counter?

A value receiver copies the struct, including its lock. A copied lock cannot coordinate callers using the original. The update also affects a copy of the value. Keep the counter at a stable address and avoid copying a mutex after first use.

## 8. Why can 16 workers slow a mutex down?

Only one worker can execute the critical section at a time. Other workers may have to wait and resume. At P=4, moving from one to 16 workers raised median cost from 3.821 to 60.741 ns per increment. There is very little independent work to overlap in this loop.

## 9. Why did an atomic reset lose 162,247 increments?

The original reset read a value, then wrote zero. Any increments between those operations escaped the first read and disappeared in the second write. Each access was atomic. The detector cannot infer the requirement that the collection total must equal the number of submitted increments.

## 10. Could CompareAndSwap implement Reset?

Yes. Load the old value and try CompareAndSwap(old, 0). On failure, reload and retry. Return the value from the successful attempt. Swap(0) expresses the same counter operation directly and avoids an application-level retry loop.

## 11. Can three atomic counters give an inconsistent snapshot?

Yes. A worker can increment Total before incrementing Accepted. A reader can also combine values from different moments. If Total must equal Accepted plus Rejected in every snapshot, update and copy the whole result under one lock. Another option is a single owner that returns complete snapshots.

## 12. What happens when several cores update the same atomic word?

All additions must take effect in a single order. Hardware coordinates access to the shared cache line. As writers move between cores, coherence traffic can limit throughput. The benchmark shows a slowdown. Quantifying that mechanism would require hardware measurements.

## 13. How does false sharing differ from actual sharing?

Two workers can write different array elements on the same cache line. Coherence operates on the line, so independent writes can interfere. That is false sharing. All workers updating one atomic word share the actual data. Padding cannot separate writers to that one word.

## 14. Why does the channel owner need no mutex around its value?

Only the owner reads and changes the local integer. Other goroutines submit commands. Channel operations coordinate delivery. The owner processes one command at a time, so its processing rate limits sustained throughput. A larger buffer can absorb a temporary burst.

## 15. Why did we use a single FIFO queue?

With separate update and query channels, select could choose a query while earlier increments were still queued. A single queue places a query after updates whose sends completed before the query started. Concurrent submissions can arrive in either order. The owner processes the order it receives.

## 16. Why give each query a private response channel?

A reply must reach the caller that sent the command. With a shared response channel, a different caller might receive it. A private channel provides that association directly. Its creation also adds a cost per read, which a benchmark with one read per batch barely exercises.

## 17. Why does Close wait for stopped?

Closing commands prevents further sends. Buffered commands can still be waiting. Receiving from stopped confirms that the owner drained the queue and reached its exit signal. The current API requires one Close after callers finish. A send racing with closure can panic.

## 18. How could a channel counter support Reset?

Add an explicit reset command carrying its own reply channel. In the owner loop, save the old value, set the value to zero and send the saved value back before processing the next command. Separate read and clear commands would reintroduce the lost-update window.

## 19. Why can workers publish local counts without a mutex?

Each worker changes a private variable and writes one distinct result slot once. The caller waits before summing the slots. This removes shared updates from the loop. The exchange is delayed visibility. A monitoring query cannot see unpublished increments.

## 20. Did atomic operations always win?

They beat mutexes at every matched worker count and P in this experiment. Local aggregation was faster when only a final total was required. At four workers and P=4, the buffered channel with capacity 128 cost 5.90 times as much as atomic per increment. Different read rates or multi-field operations can change the choice.

## 21. What would we deploy for a million events per second?

Start with one atomic counter if every completed event must be visible immediately. If delayed visibility is acceptable, try flushing every 100 events or on a timer, whichever comes first. Full batches reduce a million shared updates to about 10,000. Flush on shutdown and measure staleness during low traffic. A process crash can lose unpublished increments.

## 22. How can we check whether the compiler removed the local loop?

Inspect the generated instructions for the target architecture. The Go 1.27.5 ARM64 cross-build retained an ADD and a backward branch in the worker. This verifies the loop in that build. The resulting throughput still describes an arithmetic loop with no transaction validation.

```bash
GOOS=linux GOARCH=arm64 go test -c -o /tmp/meridian-metrics.test ./internal/metrics
go tool objdump -s 'BenchmarkWorkerLocal.func1.1$' /tmp/meridian-metrics.test
```
