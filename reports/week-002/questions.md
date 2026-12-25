# 002 · Binary frames and buffer ownership

[All questions](../questions.md) · [Lab report](README.md) · [Measurements](../../results/week-002/)

## 1. Why does a 40-byte transaction need 44 bytes on the wire?

MBP v1 reserves four bytes for the payload length. The prefix contains 40, encoded as `00 00 00 28`. Including the prefix gives a stride of 44 bytes. Counting only the payload loses four bytes per record.

| Byte range, inclusive | Field |
|---|---|
| 0–3 | Payload length |
| 4–7 | Version, type and flags |
| 8–31 | Transaction ID, timestamp and amount |
| 32–43 | Currency, merchant ID, terminal ID and acquirer ID |

## 2. Why keep the prefix if every v1 payload is fixed?

It lets a receiver reject an unexpected size after four bytes. This helps detect a framing mismatch early. A length field alone cannot identify the next valid boundary after corruption or prove that the payload is intact.

## 3. Why avoid copying the Go struct directly?

TransactionID starts at byte 16 in memory and byte 8 in the frame. Currency starts at byte 4 in memory and byte 32 in the frame. The equal payload and struct sizes hide this difference. The [encoder](../../internal/protocol/buffer.go) explicitly assigns each wire position.

## 4. Why specify big-endian byte order?

The integer 978 must produce bytes 03 D2 on every machine. A reader that reverses them sees 53,763. A reference frame with known bytes catches this error even when both local codec functions use the same wrong order.

## 5. Why convert signed fields through uint64?

The binary helpers accept unsigned words. Converting −1 to uint64 gives 64 one bits. Reading those bits and converting back to int64 restores −1. Validation can then reject the amount without the codec changing evidence about the input.

## 6. Why check both buffer size and declared length?

A 44-byte slice can declare a payload of 39. A 43-byte slice can declare 40. The first has a bad header. The second lacks data. Test each independently. Subtracting four from the slice length never inspects the header.

## 7. Why keep validation outside Decode?

A valid frame can carry an unsupported transaction version. The processor can count that rejection and continue at the next boundary. A broken frame can invalidate the boundary itself. Meridian returns a structural error and discards the partial batch result.

## 8. When should callers choose each encoder?

Use Encode for a separate result, EncodeInto to fill an existing writable region and AppendEncode to extend a sequence. Always assign the slice returned by AppendEncode. Growth may move the backing array, and the caller needs the new length even when storage stays in place.

## 9. Why can a buffer with capacity 44 still be too small?

The slice `make([]byte, 0, 44)` has no writable elements by index until it is extended. EncodeInto checks length. AppendEncode grows the length itself. Starting an append batch at length 44 accidentally adds a leading blank frame.

## 10. How can a batch have the right size and still be corrupt?

Writing frame i at offset i overlaps 43 bytes of the previous frame. Use `start := i * protocol.FrameSize`. For three frames, starts are 0, 44 and 88. Decode three distinct IDs in order to verify the stride.

## 11. What do ReportAllocs and benchmem measure?

Both enable allocation reporting. ReportAllocs applies to the benchmark that calls it. The command flag covers all benchmarks in the run. B/op measures cumulative heap bytes per operation and allocs/op counts allocations. Here an operation is an entire batch. Neither metric measures peak resident memory.

## 12. Why did a 44,000-byte output allocate 210,320 bytes?

Growing the destination can allocate several backing arrays and copy the existing prefix each time. The benchmark counts all 18 allocations. Preallocation reduced that to one 49,152-byte allocation because the allocator rounded the requested storage. The encoded length stayed 44,000.

## 13. Is preallocating 44 MB always the best choice?

One million frames require 44 million bytes. With the source array still live, the two arrays alone require about 84 MB. Ten simultaneous requests could retain about 840 MB. If the receiver accepts chunks, bound memory by reusing a smaller buffer and waiting for each write to finish.

## 14. When does buffer reuse corrupt output?

Resetting a slice with `buf[:0]` preserves its storage. An asynchronous writer may still read those bytes when the producer overwrites them. Transfer ownership, wait for completion or copy the output. A channel carrying a slice copies its descriptor and leaves its storage shared.

## 15. What did reuse actually save?

For 1,000 frames, median time fell from 16.725 µs with growth to 8.766 µs with preallocation and 7.147 µs with reuse. Reuse achieved 2.34× the throughput of growth. The initial allocation was outside the timed loop. A long-lived buffer still occupies memory.

## 16. Why process decoded records immediately?

Materializing a million decoded records needs about 40 MB in addition to the 44 MB input. A single-pass accumulator keeps one record and a result. It can return an empty result on a frame error. If processing later writes to a database, discarding a local result cannot undo those writes.

## Reproduce the experiment

Run from the repository root.

```bash
go test -count=1 ./internal/protocol ./internal/processor
go test -run='^$' -bench='^BenchmarkAppendBatch' -benchmem -cpu=1 -count=5 ./internal/protocol
```
