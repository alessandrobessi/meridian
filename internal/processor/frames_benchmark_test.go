package processor

import (
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/protocol"
)

func BenchmarkProcessFrames(b *testing.B) {
	txs := generator.Generate(BenchmarkSize, BenchmarkSeed)

	expected := Process(txs)

	buf := make([]byte, len(txs)*protocol.FrameSize)

	for i, tx := range txs {
		start := i * protocol.FrameSize
		end := start + protocol.FrameSize

		if err := protocol.EncodeInto(buf[start:end], tx); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(buf)))

	var result Result
	var err error

	for b.Loop() {
		result, err = ProcessFrames(buf)

		if err != nil {
			b.Fatal(err)
		}
	}

	if result != expected {
		b.Fatalf("got %+v, want %+v", result, expected)
	}
}
