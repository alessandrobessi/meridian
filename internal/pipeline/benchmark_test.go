package pipeline

import (
	"fmt"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/processor"
)

const (
	benchmarkSize = 100_000
	benchmarkSeed = 42
)

func BenchmarkSequential(b *testing.B) {

	txs := generator.Generate(benchmarkSize, benchmarkSeed)
	want := processor.Process(txs)

	b.SetBytes(int64(len(txs)) * 40)
	b.ReportAllocs()
	for b.Loop() {
		got := processor.Process(txs)
		if got != want {
			b.Fatalf("got %+v, want %+v", got, want)
		}
	}
}

func BenchmarkChannelCapacity(b *testing.B) {
	capacities := []int{0, 1, 16, 128, 1024, 8192}
	txs := generator.Generate(benchmarkSize, benchmarkSeed)
	want := processor.Process(txs)

	for _, capacity := range capacities {
		b.Run(fmt.Sprintf("capacity=%d", capacity),
			func(b *testing.B) {
				b.SetBytes(int64(len(txs)) * 40)
				b.ReportAllocs()
				for b.Loop() {
					got := Run(txs, capacity)
					if got != want {
						b.Fatalf("got %+v, want %+v", got, want)
					}
				}
			})
	}
}

func BenchmarkWorkerPool(b *testing.B) {
	workers := []int{1, 2, 4, 8, 16}
	capacity := 128
	txs := generator.Generate(benchmarkSize, benchmarkSeed)
	want := processor.Process(txs)

	for _, w := range workers {
		b.Run(fmt.Sprintf("workers=%d", w),
			func(b *testing.B) {
				b.SetBytes(int64(len(txs)) * 40)
				b.ReportAllocs()
				for b.Loop() {
					results := RunPool(txs, w, capacity)
					var got processor.Result

					for _, result := range results {
						got.Merge(result)
					}

					if got != want {
						b.Fatalf("got %+v, want %+v", got, want)
					}
				}
			})
	}
}

func BenchmarkFanIn(b *testing.B) {
	workers := []int{1, 2, 4, 8, 16}
	capacity := 128
	txs := generator.Generate(benchmarkSize, benchmarkSeed)
	want := processor.Process(txs)

	for _, w := range workers {
		b.Run(fmt.Sprintf("workers=%d", w),
			func(b *testing.B) {
				b.SetBytes(int64(len(txs)) * 40)
				b.ReportAllocs()
				for b.Loop() {
					got := RunFanIn(txs, w, capacity)
					if got != want {
						b.Fatalf("got %+v, want %+v", got, want)
					}
				}
			})
	}
}
