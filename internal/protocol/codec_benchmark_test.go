package protocol

import (
	"fmt"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func BenchmarkEncode(b *testing.B) {
	tx := sampleTransaction()
	b.ReportAllocs()
	b.SetBytes(44)

	for b.Loop() {
		Encode(tx)
	}
}

func BenchmarkEncodeInto(b *testing.B) {
	tx := sampleTransaction()
	dst := make([]byte, FrameSize)
	b.ReportAllocs()
	b.SetBytes(44)

	for b.Loop() {
		err := EncodeInto(dst, tx)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAppendEncode(b *testing.B) {
	tx := sampleTransaction()
	dst := make([]byte, 0, FrameSize)
	b.ReportAllocs()
	b.SetBytes(44)

	for b.Loop() {
		dst = AppendEncode(dst[:0], tx)
	}
}

func BenchmarkDecode(b *testing.B) {
	tx := sampleTransaction()
	enc := Encode(tx)
	b.ReportAllocs()
	b.SetBytes(44)

	for b.Loop() {
		_, err := Decode(enc)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRoundTrip(b *testing.B) {
	tx := sampleTransaction()
	buf := make([]byte, FrameSize)

	b.ReportAllocs()
	b.SetBytes(FrameSize)

	var decoded transaction.Transaction

	for b.Loop() {
		err := EncodeInto(buf, tx)
		if err != nil {
			b.Fatal(err)
		}

		decoded, err = Decode(buf)
		if err != nil {
			b.Fatal(err)
		}
	}

	if decoded != tx {
		b.Fatal("round-trip mismatch")
	}
}

func BenchmarkAppendBatch(b *testing.B) {
	txs := generator.Generate(1000, 42)

	b.ReportAllocs()

	for b.Loop() {
		var dst []byte

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}

func BenchmarkAppendBatchPreallocated(b *testing.B) {
	txs := generator.Generate(1000, 42)

	b.ReportAllocs()

	for b.Loop() {
		dst := make([]byte, 0, len(txs)*FrameSize)

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}

func BenchmarkAppendBatchReuse(b *testing.B) {
	txs := generator.Generate(1000, 42)

	dst := make([]byte, 0, len(txs)*FrameSize)

	b.ReportAllocs()

	for b.Loop() {
		dst = dst[:0]

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}

func BenchmarkEncodeDataset(b *testing.B) {
	sizes := []int{
		1,
		100,
		1_000,
		10_000,
		100_000,
		1_000_000,
	}

	for _, n := range sizes {
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			txs := generator.Generate(n, 42)

			dst := make([]byte, n*FrameSize)

			b.ReportAllocs()
			b.SetBytes(int64(n) * FrameSize)

			for b.Loop() {
				for i, tx := range txs {
					start := i * FrameSize
					end := start + FrameSize

					err := EncodeInto(dst[start:end], tx)
					if err != nil {
						b.Fatal(err)
					}
				}
			}

			firstTxDecoded, err := Decode(dst[:FrameSize])
			if err != nil {
				b.Fatal(err)
			}

			if firstTxDecoded != txs[0] {
				b.Fatal("round-trip mismatch")
			}

			lastTxDecoded, err := Decode(dst[(n-1)*FrameSize : n*FrameSize])
			if err != nil {
				b.Fatal(err)
			}

			if lastTxDecoded != txs[n-1] {
				b.Fatal("round-trip mismatch")
			}
		})
	}
}
