package pipeline

import (
	"fmt"
	"slices"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/processor"
)

func TestRunFanIn(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		workers  int
		capacity int
	}{
		{"empty", 0, 4, 16},
		{"single transaction", 1, 1, 0},
		{"single worker", 10000, 1, 0},
		{"unbuffered", 10000, 4, 0},
		{"small buffer", 10000, 4, 1},
		{"buffered", 10000, 4, 128},
		{"large buffer", 10000, 4, 16384},
		{"many workers", 10000, 32, 128},
		{"more workers than jobs", 5, 32, 0},
		{"zero workers", 10000, 0, 128},
		{"negative workers", 10000, -4, 128},
		{"negative capacity", 10000, 4, -1},
		{"large workload", 100000, 8, 256},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txs := generator.Generate(tt.n, 42)

			want := processor.Process(txs)

			got := RunFanIn(
				txs,
				tt.workers,
				tt.capacity,
			)

			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestRunFanInNil(t *testing.T) {
	got := RunFanIn(nil, 4, 128)

	if got != (processor.Result{}) {
		t.Fatalf("got %+v, want zero result", got)
	}
}

func TestRunFanInConfigurations(t *testing.T) {
	txs := generator.Generate(10000, 42)
	want := processor.Process(txs)

	workers := []int{1, 2, 4, 8, 16}
	capacities := []int{0, 1, 16, 128, 1024}

	for _, w := range workers {
		for _, c := range capacities {
			name := fmt.Sprintf(
				"workers=%d/capacity=%d", w, c,
			)

			t.Run(name, func(t *testing.T) {
				got := RunFanIn(txs, w, c)

				if got != want {
					t.Fatalf(
						"got %+v, want %+v",
						got, want,
					)
				}
			})
		}
	}
}

func TestRunFanInDeterminism(t *testing.T) {
	txs := generator.Generate(10000, 42)
	want := processor.Process(txs)

	for i := range 20 {
		got := RunFanIn(txs, 4, 128)

		if got != want {
			t.Fatalf(
				"iteration %d: got %+v, want %+v",
				i, got, want,
			)
		}
	}
}

func TestRunFanInInputImmutability(t *testing.T) {
	txs := generator.Generate(10000, 42)
	before := slices.Clone(txs)

	RunFanIn(txs, 4, 128)

	if !slices.Equal(txs, before) {
		t.Fatal("RunFanIn modified its input")
	}
}

func TestRunFanInInvariants(t *testing.T) {
	txs := generator.Generate(10000, 42)
	got := RunFanIn(txs, 4, 128)

	if got.Total != uint64(len(txs)) {
		t.Fatalf(
			"total=%d, want %d",
			got.Total, len(txs),
		)
	}

	if got.Accepted+got.Rejected != got.Total {
		t.Fatal("accepted + rejected != total")
	}

	if got.Purchases > got.Accepted {
		t.Fatal("purchases > accepted")
	}
}
