# 001 · Transaction layout, validation and measurement

[All questions](../questions.md) · [Lab report](README.md) · [Measurements](../../results/week-001/)

## 1. Why did moving fields save eight bytes per transaction?

On Linux ARM64 the first three fields used four bytes. The next 64-bit field needed an eight-byte boundary. Go inserted four bytes at offsets 4–7, two before MerchantID at 34–35 and two at the end at 46–47. Moving Currency and AcquirerID into the first gap and grouping the 32-bit IDs removed all three gaps. One million records now occupy 8 MB less in the backing array.

| Layout | Bytes 0–3 | Bytes 4–7 | Bytes 8–15 | Bytes 16–39 | Bytes 40–47 |
|---|---|---|---|---|---|
| Original | Header fields | Padding | Transaction ID | Time, amount, currency, padding and merchant ID | Terminal ID, acquirer ID and padding |
| Current | Header fields | Currency and acquirer ID | Merchant and terminal IDs | Transaction ID, time and amount | — |

## 2. Does each transaction need a header to record its existence?

A slice stores a reference to its backing array, a length and a capacity. The array stores consecutive transaction values. Each element occupies 40 bytes here. The runtime can maintain allocation metadata separately. A size measurement of one element excludes that metadata and the slice descriptor.

## 3. Why use a value receiver for Validate?

Every field is a scalar. The receiver gets its own value, so assignments to its fields cannot change the caller’s record. If a future field holds a slice, both copies can still refer to the same bytes. Revisit the guarantee when adding reference fields.

## 4. Why store amounts in cents?

The amount 12,599 represents €125.99 exactly. Integer addition preserves each cent within the range of int64. A production accumulator also needs an overflow policy. Supporting other currencies would require a rule for each currency’s minor unit.

## 5. Why use a mask when flags above 31 already fail?

The expression `flags &^ AllowedFlags` leaves only forbidden bits. A numeric bound happens to work for 0x001F because all five low bits are permitted. If bit 2 becomes reserved, the value 4 still passes the numeric bound. A revised mask rejects it.

## 6. Why test numeric transaction types when Go already gives them names?

The wire carries 1 for Purchase and 5 for BalanceInquiry. Inserting a constant in an iota block can silently renumber later values. Tests against literal protocol numbers detect that compatibility break even when the encoder and decoder change together.

## 7. Why can a transaction pass one check and still be invalid?

A balance inquiry requires zero cents. A purchase requires a positive amount. The same amount has different meanings for different types. Table tests should change both fields together and check which error wins when several fields fail.

## 8. Why use a seed and still test the distribution?

A fixed seed lets two implementations process identical input. A wrong threshold can produce the same wrong mix every time. In the recorded sample, purchases accounted for 69.90% against a 70% target. Check the mix with a tolerance and test threshold boundaries independently.

## 9. How could the generator accidentally reject more than 1%?

A draw from `Int64N(1_000_000)` can produce zero. A zero purchase introduces an unintended rejection. The [generator](../../internal/generator/generator.go) adds one, then sets inquiries to zero. This isolates the planned version error on every hundredth record.

## 10. Why does a nil slice need no special branch?

Its length is zero and range executes zero iterations. A zero Result already represents an empty batch. The same loop handles nil and empty inputs. An API that serializes slices may still distinguish nil from an empty slice.

## 11. Why validate before adding to purchase totals?

A purchase with an invalid version must increase Total and Rejected exactly once. Adding its amount first would inflate revenue even if the counts balance. Test a rejected purchase with a large amount to expose the error.

## 12. Why did the index loop win?

The million-record medians were 4.310 ms by index, 4.579 ms by pointer and 4.789 ms by value. Indexing lets the compiler access fields directly. The timings alone cannot tell us which copies survived compilation. Compare generated instructions before attributing the difference to copying.

## 13. How can 10% less time mean 11.1% more throughput?

Time fell by 1 − 4.310/4.789. Throughput rose by 4.789/4.310 − 1. The denominators differ. Always state whether a percentage describes time saved or work completed per second.

## 14. Does 9.28 GB/s measure physical memory bandwidth?

The benchmark divides 40 million logical input bytes by 4.310 ms. Cache hits, repeated reads and fields omitted by the compiler can all change physical traffic. Measuring DRAM bandwidth requires separate hardware evidence.

## 15. What does the cached label in go test mean?

Go can reuse a successful package test result when relevant inputs have not changed. Use `-count=1` to force a fresh test. Processor caches are a separate issue. Reusing the same data in a benchmark can affect timings even when the test result cache is disabled.

## Reproduce the experiment

Run from the repository root.

```bash
go test -count=1 -v -run TestMemoryLayout ./internal/transaction
go test -run='^$' -bench='^BenchmarkProcess(Value|Index|Pointer)$' -benchmem -cpu=1 -count=5 ./internal/processor
```
