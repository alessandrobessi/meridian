package metrics

import (
	"fmt"
	"sync"
	"testing"
)

const benchmarkIncrements = 100_000

var benchmarkWorkers = []int{1, 2, 4, 8, 16}

func BenchmarkUnsafeSequential(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		var c UnsafeCounter

		for range benchmarkIncrements {
			c.Inc()
		}

		if got := c.Value(); got != benchmarkIncrements {
			b.Fatalf("got %d, want %d", got, benchmarkIncrements)
		}
	}
}

func BenchmarkMutex(b *testing.B) {
	for _, workers := range benchmarkWorkers {
		b.Run(fmt.Sprintf("workers=%d", workers),
			func(b *testing.B) {
				b.ReportAllocs()

				increments := benchmarkIncrements / workers

				for b.Loop() {
					var c MutexCounter
					var wg sync.WaitGroup

					for range workers {
						wg.Go(func() {
							for range increments {
								c.Inc()
							}
						})
					}

					wg.Wait()

					if got := c.Value(); got != benchmarkIncrements {
						b.Fatalf("got %d, want %d",
							got, benchmarkIncrements)
					}
				}
			})
	}
}

func BenchmarkAtomic(b *testing.B) {
	for _, workers := range benchmarkWorkers {
		b.Run(fmt.Sprintf("workers=%d", workers),
			func(b *testing.B) {
				b.ReportAllocs()

				increments := benchmarkIncrements / workers

				for b.Loop() {
					var c AtomicCounter
					var wg sync.WaitGroup

					for range workers {
						wg.Go(func() {
							for range increments {
								c.Inc()
							}
						})
					}

					wg.Wait()

					if got := c.Value(); got != benchmarkIncrements {
						b.Fatalf("got %d, want %d",
							got, benchmarkIncrements)
					}
				}
			})
	}
}

func BenchmarkChannel(b *testing.B) {
	capacities := []int{0, 128, 1024}

	for _, capacity := range capacities {
		for _, workers := range benchmarkWorkers {
			name := fmt.Sprintf(
				"capacity=%d/workers=%d",
				capacity,
				workers,
			)

			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()

				increments := benchmarkIncrements / workers

				for b.Loop() {
					c := NewChannelCounter(capacity)
					var wg sync.WaitGroup

					for range workers {
						wg.Go(func() {
							for range increments {
								c.Inc()
							}
						})
					}

					wg.Wait()

					got := c.Value()
					c.Close()

					if got != benchmarkIncrements {
						b.Fatalf("got %d, want %d",
							got, benchmarkIncrements)
					}
				}
			})
		}
	}
}

func BenchmarkWorkerLocal(b *testing.B) {
	for _, workers := range benchmarkWorkers {
		b.Run(fmt.Sprintf("workers=%d", workers),
			func(b *testing.B) {
				b.ReportAllocs()

				increments := benchmarkIncrements / workers

				for b.Loop() {
					results := make([]uint64, workers)

					var wg sync.WaitGroup

					for i := range workers {
						wg.Go(func() {
							var local uint64

							for range increments {
								local++
							}

							results[i] = local
						})
					}

					wg.Wait()

					var total uint64

					for _, result := range results {
						total += result
					}

					if total != benchmarkIncrements {
						b.Fatalf("got %d, want %d",
							total, benchmarkIncrements)
					}
				}
			})
	}
}
