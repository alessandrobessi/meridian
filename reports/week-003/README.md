# From bytes to messages in Go

**Alessandro Bessi · BessiLabs · Meridian Engineering Report 003 · 24 December 2026**

A read returns 100 bytes. Meridian can decode two 44-byte frames, but what should happen to the remaining 12 bytes? If more data can arrive, the caller must keep them. If the stream has ended, the third frame is truncated. That distinction shaped the two interfaces I added to Meridian.

The choice of who owns the buffer also affected performance. In the first comparison, reusing a buffer reduced the median time per frame from **35.72 to 21.09 ns**. After I added error offsets, the reusable reader measured **25.36 ns per successful read** and still reported zero heap allocations per operation.

## Where a frame ends

[MBP v1](../../docs/protocol/v1.md) uses a four-byte big-endian prefix followed by 40 bytes of payload. A decoder can reject an invalid length as soon as the prefix arrives. Waiting for the declared payload would serve no purpose because v1 accepts only 40.

| Available input | ParseFrame on a slice | FrameReader at end of stream |
| --- | --- | --- |
| Empty | Incomplete, consume zero | Clean EOF |
| One to three prefix bytes | Incomplete, consume zero | Unexpected EOF |
| Complete prefix declaring a length other than 40 | Invalid length, consume zero | Invalid length, prefix already read |
| Valid prefix and fewer than 40 payload bytes | Incomplete, consume zero | Unexpected EOF |
| One or more complete valid frames | Consume the first 44 bytes | Read one frame |

The [slice parser](../../internal/protocol/parser.go) leaves the caller in control of the input. After an incomplete result, the caller appends new bytes before retrying. The [stream reader](../../internal/protocol/reader.go) uses two calls to io.ReadFull. If the second call returns EOF before reading any payload, the reader converts it to io.ErrUnexpectedEOF. The prefix already started a frame.

For the 100-byte example, [FrameReader](../../internal/protocol/frame_reader.go) returns two transactions. If the stream then ends, the third call returns a [FrameError](../../internal/protocol/errors.go) at **offset 88**, where the failed frame began. The caller can recover the offset with errors.As and check the cause with errors.Is. A clean EOF remains unwrapped. After a read failure, the caller must stop or explicitly restore alignment before continuing.

## What buffer ownership costs

I reset a bytes.Reader to the same encoded transaction inside each timed iteration. Both functions used the same parsing helper. The standalone function created a local array for each call. The reusable reader held its array for the lifetime of the instance. Construction took place before timing.

| Measurement | Median ns/frame | Million frames/s | B/op | Allocations/op |
| --- | ---: | ---: | ---: | ---: |
| Standalone ReadFrame | 35.72 | 28.00 | 48 | 1 |
| FrameReader before offsets | 21.09 | 47.42 | 0 | 0 |
| FrameReader with offsets, separate run | 25.36 | 39.43 | 0 | 0 |

In the [first comparison](../../results/week-003/frame-reader.txt), reuse saved 14.63 ns per call and increased throughput by 69.4%. The [compiler diagnostics](../../results/week-003/escape-analysis.txt) show that the standalone array escaped to the heap. The reader instance can also escape, but repeated reads use the same storage. One reader per stream keeps ownership explicit. Concurrent calls on one instance require synchronization.

The [later run](../../results/week-003/frame-reader-errors.txt) measured 4.27 ns more per call than the earlier reusable reader. I did not repeat the baseline alongside it. The difference cannot establish the cost of offset tracking alone. All inputs were valid, so the benchmark excludes the cost of constructing and formatting errors.

I took the median of five measurements per case on Linux ARM64 with one Go execution slot. Throughput is 1,000 divided by median ns/frame, in millions of frames per second. The figures include the in-memory reset and exclude network I/O, business validation and aggregation.

## What the tests establish

The [reader tests](../../internal/protocol/reader_test.go) cover fragmented reads, truncation and underlying I/O failures. The [archived test run](../../results/week-003/protocol-tests.txt) reported 98.1% statement coverage before the structured-error and fuzz additions. Coverage for the final revision requires a fresh run.

I ran three [codec properties](../../internal/protocol/codec_fuzz_test.go) for five minutes each with two workers.

| Property and log | Seeds | Executions | Result |
| --- | ---: | ---: | --- |
| [Round trip across all ten fields](../../results/week-003/fuzz-TransactionRoundTrip.txt) | 7 | 39,035,789 | Pass |
| [Agreement across encoding APIs](../../results/week-003/fuzz-EncoderEquivalence.txt) | 7 | 26,857,365 | Pass |
| [Two appended frames retain order and values](../../results/week-003/fuzz-AppendComposition.txt) | 5 | 29,753,267 | Pass |
| **Total** | **19** | **95,646,421** | **Pass** |

I excluded the separate [round-trip log](../../results/week-003/fuzz-roundtrip.txt) to count each named experiment once. Executions can repeat inputs. All three runs reported zero new coverage-expanding cases beyond the seeds. The tests generated transaction values and encoded them into structurally valid frames. They did not fuzz arbitrary malformed stream bytes. Golden vectors remain essential because all encoders share a field mapping and can agree on the same error.

## Reproduce the measurements

Use a fresh clone with Go 1.27.5. The commands check out the published revisions in experiment order. Each fuzz run generates its own sequence of inputs.

```bash
git clone https://github.com/alessandrobessi/meridian.git
cd meridian
git checkout --detach f963fa6092d6d3595625c032f7ece57168844fb7
go test -run='^$' -bench='^Benchmark(ReadFrame|FrameReader)$' -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/protocol

git checkout --detach edb7b91575cc5d34d8263de111bc60bc507fca89
go test -run='^$' -bench='^BenchmarkFrameReader$' -benchmem -benchtime=3s -count=5 -cpu=1 ./internal/protocol

git checkout --detach 10b942ff954a387fec80de51631531a79ebc4824
go test -count=1 -cover ./internal/protocol
for target in TransactionRoundTrip EncoderEquivalence AppendComposition; do
    go test -run='^$' -fuzz="^Fuzz${target}$" -fuzztime=5m -parallel=2 ./internal/protocol || break
done
```

## Next experiment

I will keep one reader responsible for framing each stream. A bounded worker pool can then receive decoded transaction values. The first correctness check will compare the submitted and completed transaction IDs to detect losses and duplicates, even when the totals match.
