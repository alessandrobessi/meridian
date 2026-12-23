package processor

import (
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
)

const (
	BenchmarkSize = 1_000_000
	BenchmarkSeed = 42
)

func BenchmarkProcessValue(b *testing.B) {
	txs := generator.Generate(BenchmarkSize, BenchmarkSeed)

	b.ReportAllocs()
	b.SetBytes(int64(len(txs)) * 40)

	for b.Loop() {
		Process(txs)
	}
}
