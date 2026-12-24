package processor

import (
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/protocol"
)

func TestProcessFramesEquivalence(t *testing.T) {
	sizes := []int{0, 1, 99, 100, 101, 1000, 100_000}

	for _, n := range sizes {
		txs := generator.Generate(n, 42)

		data := make([]byte, 0, n*protocol.FrameSize)

		for _, tx := range txs {
			data = protocol.AppendEncode(data, tx)
		}

		expected := Process(txs)

		got, err := ProcessFrames(data)
		if err != nil {
			t.Fatal(err)
		}

		if got != expected {
			t.Fatalf(
				"n=%d: got %+v, want %+v",
				n, got, expected,
			)
		}
	}
}

func TestProcessFramesInvalidSize(t *testing.T) {
	sizes := []int{1, 4, 43, 45, 87, 89}

	for _, size := range sizes {
		data := make([]byte, size)

		result, err := ProcessFrames(data)

		if err == nil {
			t.Errorf("expected error for size %d", size)
		}

		if result != (Result{}) {
			t.Error("expected empty result")
		}
	}
}

func TestProcessFramesMalformedFrame(t *testing.T) {
	txs := generator.Generate(3, 42)

	var data []byte

	for _, tx := range txs {
		data = protocol.AppendEncode(data, tx)
	}

	// Corrupt the second frame's length prefix.
	data[protocol.FrameSize+3] = 0xFF

	result, err := ProcessFrames(data)

	if err == nil {
		t.Fatal("expected decoding error")
	}

	if result != (Result{}) {
		t.Fatal("expected empty result on structural failure")
	}
}

func TestProcessFramesAllocations(t *testing.T) {
	txs := generator.Generate(1000, 42)

	data := make([]byte, 0, len(txs)*protocol.FrameSize)

	for _, tx := range txs {
		data = protocol.AppendEncode(data, tx)
	}

	var result Result
	var err error

	allocs := testing.AllocsPerRun(100, func() {
		result, err = ProcessFrames(data)
	})

	if err != nil {
		t.Fatal(err)
	}

	if result != Process(txs) {
		t.Fatal("incorrect result")
	}

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}
