package pipeline

import (
	"slices"
	"testing"
	"time"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/processor"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

// combineResults is a test-only aggregation helper.
func combineResults(results []processor.Result) processor.Result {
	var total processor.Result

	for _, r := range results {
		total.Total += r.Total
		total.Accepted += r.Accepted
		total.Rejected += r.Rejected
		total.Purchases += r.Purchases
		total.PurchaseAmount += r.PurchaseAmount
	}

	return total
}

func TestRunPoolSingleWorker(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	results := RunPool(txs, 1, 64)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	want := processor.Process(txs)

	if results[0] != want {
		t.Fatalf("got %+v, want %+v", results[0], want)
	}
}

func TestRunPoolMultipleWorkers(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	results := RunPool(txs, 4, 128)

	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(results))
	}

	got := combineResults(results)
	want := processor.Process(txs)

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRunPoolEmpty(t *testing.T) {
	results := RunPool(nil, 4, 64)

	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(results))
	}

	for i, result := range results {
		if result != (processor.Result{}) {
			t.Errorf("worker %d returned %+v", i, result)
		}
	}
}

func TestRunPoolInvalidConfiguration(t *testing.T) {
	txs := generator.Generate(1000, 42)

	cases := []struct {
		workers  int
		capacity int
	}{
		{-1, -1},
		{0, 0},
		{0, 64},
		{-10, 128},
		{4, -1},
	}

	for _, tc := range cases {
		results := RunPool(txs, tc.workers, tc.capacity)

		expectedWorkers := max(1, tc.workers)

		if len(results) != expectedWorkers {
			t.Fatalf(
				"workers=%d: expected %d results, got %d",
				tc.workers, expectedWorkers, len(results),
			)
		}

		if combineResults(results) != processor.Process(txs) {
			t.Fatalf("incorrect result for %+v", tc)
		}
	}
}

func TestRunPoolUnbuffered(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	got := combineResults(RunPool(txs, 4, 0))
	want := processor.Process(txs)

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRunPoolMoreWorkersThanJobs(t *testing.T) {
	txs := generator.Generate(3, 42)

	results := RunPool(txs, 16, 0)

	if len(results) != 16 {
		t.Fatalf("expected 16 results, got %d", len(results))
	}

	got := combineResults(results)
	want := processor.Process(txs)

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRunPoolEquivalence(t *testing.T) {
	sizes := []int{0, 1, 99, 100, 101, 1000, 10_000}
	workerCounts := []int{1, 2, 4, 8, 16}
	capacities := []int{0, 1, 64, 1024}

	for _, n := range sizes {
		txs := generator.Generate(n, 42)
		want := processor.Process(txs)

		for _, workers := range workerCounts {
			for _, capacity := range capacities {
				results := RunPool(txs, workers, capacity)

				got := combineResults(results)

				if got != want {
					t.Fatalf(
						"n=%d workers=%d capacity=%d: got %+v, want %+v",
						n, workers, capacity, got, want,
					)
				}
			}
		}
	}
}

func TestRunPoolWorkerInvariants(t *testing.T) {
	txs := generator.Generate(100_000, 42)

	results := RunPool(txs, 8, 256)

	for i, r := range results {
		if r.Total != r.Accepted+r.Rejected {
			t.Errorf("worker %d: conservation violated", i)
		}

		if r.Purchases > r.Accepted {
			t.Errorf("worker %d: invalid purchase count", i)
		}

		if r.PurchaseAmount < 0 {
			t.Errorf("worker %d: negative purchase total", i)
		}
	}
}

func TestRunPoolImmutability(t *testing.T) {
	txs := generator.Generate(10_000, 42)
	original := slices.Clone(txs)

	RunPool(txs, 4, 128)

	if !slices.Equal(txs, original) {
		t.Fatal("input modified")
	}
}

func TestRunPoolDeterminism(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	expected := processor.Process(txs)

	for i := 0; i < 20; i++ {
		got := combineResults(RunPool(txs, 4, 64))

		if got != expected {
			t.Fatalf("inconsistent result at iteration %d", i)
		}
	}
}

func TestRunPoolTermination(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	done := make(chan []processor.Result, 1)

	go func() {
		done <- RunPool(txs, 8, 0)
	}()

	select {
	case results := <-done:
		got := combineResults(results)

		if got.Total != uint64(len(txs)) {
			t.Fatal("incomplete processing")
		}

	case <-time.After(5 * time.Second):
		t.Fatal("possible deadlock")
	}
}

func TestRunPoolDistribution(t *testing.T) {
	const n = 100_000

	txs := generator.Generate(n, 42)

	results := RunPool(txs, 4, 128)

	var processed uint64

	for i, r := range results {
		percentage := float64(r.Total) / float64(n) * 100

		t.Logf(
			"Worker %d: %d transactions (%.2f%%)",
			i, r.Total, percentage,
		)

		processed += r.Total
	}

	if processed != n {
		t.Fatalf("expected %d, got %d", n, processed)
	}
}

func TestRunPoolAllInvalid(t *testing.T) {
	txs := make([]transaction.Transaction, 1000)

	results := RunPool(txs, 4, 64)

	got := combineResults(results)

	if got.Total != 1000 || got.Rejected != 1000 {
		t.Fatalf("unexpected result: %+v", got)
	}
}
