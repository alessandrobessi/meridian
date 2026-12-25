# 003 · Stream boundaries, error handling and fuzzing

[All questions](../questions.md) · [Lab report](README.md) · [Measurements](../../results/week-003/)

## 1. Why can a single read fail to return a whole frame?

A byte stream can split a frame anywhere. A read may return two prefix bytes, and the next may contain the rest of that frame plus part of another. The receiver must retain incomplete bytes and advance only after it has a complete frame.

| Input at the current position | Slice parser | Stream reader at EOF |
|---|---|---|
| Empty | Wait for input | Clean end |
| 1–3 prefix bytes | Wait for input | Unexpected EOF |
| Four bytes declaring 39 | Invalid length | Invalid length |
| Valid prefix, 0–39 body bytes | Wait for input | Unexpected EOF |
| Complete frame | Consume 44 bytes | Return one value |

## 2. Why have Decode, ParseFrame and ReadFrame?

Decode accepts exactly one frame. ParseFrame examines the front of a caller-owned slice and reports consumption. ReadFrame requests bytes from a reader and can block. Choosing the API determines who stores partial input and who decides when to wait.

## 3. What should happen with 90 valid stream bytes?

Two calls to ParseFrame consume 44 bytes each. A third sees two prefix bytes and returns ErrIncompleteFrame with zero consumption. Preserve those two bytes for the next arrival. If the stream ends there, report truncation.

## 4. Why validate the length before waiting for a full frame?

A prefix of FF FF FF FF already violates MBP v1. Waiting for 40 more bytes delays a decision the receiver can make now. Allocating from the claimed size could request nearly 4 GiB. Meridian checks against the fixed size first.

## 5. Why return zero consumption for a bad prefix?

The [parser](../../internal/protocol/parser.go) has no reliable rule for locating a new boundary. Skipping four bytes might reinterpret the transaction body as a new prefix. Stop on the invalid length. Retrying unchanged input would loop forever.

## 6. How can the same EOF signal mean two different things?

At the start of the next prefix, zero bytes and EOF mean clean completion. After a valid prefix, zero payload bytes and EOF mean a promised frame is missing. The reader converts that second EOF to ErrUnexpectedEOF so a truncated final record cannot disappear silently.

## 7. Why remove the byte-count checks after ReadFull?

For a nonempty destination, a nil error means the destination is full. A partial read followed by EOF already produces ErrUnexpectedEOF. Handle the error first and preserve unrelated errors. A separate count check on the success path cannot discover a short read.

## 8. Why did a local array move to the heap?

In the measured build, escape analysis could not prove that the buffer passed through the reader interface stayed local. The compiler reported `moved to heap: buf`. The 44-byte array cost 48 heap bytes per call in that benchmark. A different call site can produce a different result.

## 9. What did the reusable reader change?

A FrameReader owns one scratch array across reads. The standalone median was 35.72 ns per frame with one allocation. Reuse measured 21.09 ns with zero per-frame allocations. The offset-aware version measured 25.36 ns separately. A separate run cannot isolate the cost of the offset increment.

## 10. Can two goroutines share one FrameReader?

They would share the scratch array, stream position and offset. One could read the next prefix while the other waits for its payload. Give the stream one reader and distribute complete decoded values. The scalar result remains valid after the next read.

## 11. Which offset should an error report?

After three complete frames, the next frame begins at byte 132. Even if the reader consumes four prefix bytes and seven payload bytes, report 132. This identifies the failed record. The underlying reader may already be at byte 143. Recovery requires an explicit restart policy.

## 12. Why implement Unwrap on FrameError?

A caller can use `errors.Is(err, io.ErrUnexpectedEOF)` to classify truncation and `errors.As(err, &fe)` with `var fe *FrameError` to obtain the offset. This keeps program logic independent of message wording. Clean EOF remains unwrapped.

## 13. Why can millions of fuzz executions test only one transaction?

If the callback accepts random fields and then encodes an unchanged sample, every execution exercises the same record. Assign the generated values to the transaction. For append tests, make the two IDs distinct so swapping the frames becomes visible.

## 14. What can round-trip fuzzing miss?

An encoder and decoder can both reverse currency bytes and still agree. The three properties check round trips, encoder agreement and append order. The recorded 95,646,421 executions found no counterexample. An independent golden frame checks wire compatibility. Arbitrary malformed byte slices need a separate decoder test.

## 15. How would you test every truncation boundary cheaply?

Encode one valid frame and test all prefix lengths from 0 through 44. For lengths 1 through 43, expect unexpected EOF from the stream and zero consumption from the slice parser. Also test a valid first frame followed by each truncated prefix to verify the next offset.

## Reproduce the experiment

Run from the repository root.

```bash
go test -count=1 ./internal/protocol
go test -run='^$' -fuzz='^FuzzAppendComposition$' -fuzztime=10s ./internal/protocol
```
