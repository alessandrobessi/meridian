package pipeline

import (
	"slices"
	"testing"
	"time"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/processor"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func TestRunNil(t *testing.T) {
	got := Run(nil, 0)

	if got != (processor.Result{}) {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestRunEmpty(t *testing.T) {
	txs := []transaction.Transaction{}

	got := Run(txs, 10)

	if got != (processor.Result{}) {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestRunSingle(t *testing.T) {
	txs := generator.Generate(1, 42)

	got := Run(txs, 0)
	want := processor.Process(txs)

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRunEquivalence(t *testing.T) {
	sizes := []int{0, 1, 99, 100, 101, 1000, 10_000}
	capacities := []int{-1, 0, 1, 8, 64, 1024}

	for _, n := range sizes {
		txs := generator.Generate(n, 42)
		want := processor.Process(txs)

		for _, capacity := range capacities {
			got := Run(txs, capacity)

			if got != want {
				t.Fatalf(
					"n=%d capacity=%d: got %+v, want %+v",
					n, capacity, got, want,
				)
			}
		}
	}
}

func TestProducerOrder(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	ch := make(chan transaction.Transaction, 64)

	go produce(txs, ch)

	i := 0

	for tx := range ch {
		if i >= len(txs) {
			t.Fatal("unexpected additional transaction")
		}

		if tx != txs[i] {
			t.Fatalf("incorrect order at index %d", i)
		}

		i++
	}

	if i != len(txs) {
		t.Fatalf("received %d, expected %d", i, len(txs))
	}
}

func TestProducerExactlyOnce(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	ch := make(chan transaction.Transaction, 128)

	go produce(txs, ch)

	seen := make(map[uint64]int)

	for tx := range ch {
		seen[tx.TransactionID]++
	}

	if len(seen) != len(txs) {
		t.Fatalf(
			"received %d unique IDs, expected %d",
			len(seen), len(txs),
		)
	}

	for _, tx := range txs {
		if seen[tx.TransactionID] != 1 {
			t.Fatalf(
				"ID %d received %d times",
				tx.TransactionID,
				seen[tx.TransactionID],
			)
		}
	}
}

func TestRunImmutability(t *testing.T) {
	txs := generator.Generate(10_000, 42)
	original := slices.Clone(txs)

	Run(txs, 128)

	if !slices.Equal(txs, original) {
		t.Fatal("pipeline modified input")
	}
}

func TestRunDeterminism(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	expected := Run(txs, 64)

	for i := 0; i < 10; i++ {
		got := Run(txs, 64)

		if got != expected {
			t.Fatalf("non-deterministic result at run %d", i)
		}
	}
}

func TestRunTermination(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	done := make(chan processor.Result, 1)

	go func() {
		done <- Run(txs, 0)
	}()

	select {
	case result := <-done:
		if result.Total != uint64(len(txs)) {
			t.Fatal("incomplete processing")
		}

	case <-time.After(5 * time.Second):
		t.Fatal("possible deadlock")
	}
}

func TestConsumeClosedChannel(t *testing.T) {
	ch := make(chan transaction.Transaction)

	close(ch)

	got := consume(ch)

	if got != (processor.Result{}) {
		t.Fatalf("unexpected result: %+v", got)
	}
}
