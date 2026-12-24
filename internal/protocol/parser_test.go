package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func TestParseFrameValid(t *testing.T) {
	original := sampleTransaction()
	frame := Encode(original)

	got, consumed, err := ParseFrame(frame)

	if err != nil {
		t.Fatal(err)
	}

	if consumed != FrameSize {
		t.Fatalf("expected 44 bytes, got %d", consumed)
	}

	if got != original {
		t.Fatalf("got %+v, want %+v", got, original)
	}
}

func TestParseFrameNil(t *testing.T) {
	tx, consumed, err := ParseFrame(nil)

	if !errors.Is(err, ErrIncompleteFrame) {
		t.Fatalf("unexpected error: %v", err)
	}

	if consumed != 0 || tx != (transaction.Transaction{}) {
		t.Fatal("unexpected partial result")
	}
}

func TestParseFrameIncompletePrefix(t *testing.T) {
	for size := 0; size < LengthSize; size++ {
		data := make([]byte, size)

		tx, consumed, err := ParseFrame(data)

		if !errors.Is(err, ErrIncompleteFrame) {
			t.Errorf("size=%d: unexpected error: %v", size, err)
		}

		if consumed != 0 {
			t.Errorf("size=%d: consumed %d bytes", size, consumed)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("size=%d: expected zero transaction", size)
		}
	}
}

func TestParseFrameIncompletePayload(t *testing.T) {
	frame := Encode(sampleTransaction())

	for size := LengthSize; size < FrameSize; size++ {
		tx, consumed, err := ParseFrame(frame[:size])

		if !errors.Is(err, ErrIncompleteFrame) {
			t.Errorf("size=%d: unexpected error: %v", size, err)
		}

		if consumed != 0 {
			t.Errorf("size=%d: consumed %d bytes", size, consumed)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("size=%d: expected zero transaction", size)
		}
	}
}

func TestParseFrameInvalidLength(t *testing.T) {
	lengths := []uint32{
		0, 1, 39, 41, 44, 100, 1024, math.MaxUint32,
	}

	for _, length := range lengths {
		frame := Encode(sampleTransaction())

		binary.BigEndian.PutUint32(frame[:4], length)

		tx, consumed, err := ParseFrame(frame)

		if !errors.Is(err, ErrInvalidPayloadLength) {
			t.Errorf("length=%d: unexpected error: %v", length, err)
		}

		if consumed != 0 || tx != (transaction.Transaction{}) {
			t.Errorf("length=%d: unexpected partial result", length)
		}
	}
}

func TestParseFrameRejectsInvalidPrefixImmediately(t *testing.T) {
	data := []byte{0xFF, 0xFF, 0xFF, 0xFF}

	_, consumed, err := ParseFrame(data)

	if !errors.Is(err, ErrInvalidPayloadLength) {
		t.Fatalf("expected invalid length, got %v", err)
	}

	if consumed != 0 {
		t.Fatal("malformed prefix consumed bytes")
	}
}

func TestParseFrameMultipleFrames(t *testing.T) {
	txs := generator.Generate(3, 42)

	var data []byte

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	got, consumed, err := ParseFrame(data)

	if err != nil {
		t.Fatal(err)
	}

	if got != txs[0] {
		t.Fatal("incorrect first transaction")
	}

	if consumed != FrameSize {
		t.Fatalf("unexpected consumption: %d", consumed)
	}

	if len(data[consumed:]) != 2*FrameSize {
		t.Fatal("incorrect remaining data")
	}
}

func TestParseFrameTrailingBytes(t *testing.T) {
	original := sampleTransaction()

	data := Encode(original)
	data = append(data, 0xAA, 0xBB, 0xCC)

	got, consumed, err := ParseFrame(data)

	if err != nil {
		t.Fatal(err)
	}

	if got != original || consumed != FrameSize {
		t.Fatal("incorrect parsed frame")
	}

	expected := []byte{0xAA, 0xBB, 0xCC}

	if !bytes.Equal(data[consumed:], expected) {
		t.Fatal("trailing bytes changed")
	}
}

func TestParseFrameSequentialConsumption(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	data := make([]byte, 0, len(txs)*FrameSize)

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	for i, original := range txs {
		got, consumed, err := ParseFrame(data)

		if err != nil {
			t.Fatalf("index=%d: %v", i, err)
		}

		if got != original {
			t.Fatalf("index=%d: transaction mismatch", i)
		}

		if consumed != FrameSize {
			t.Fatalf("index=%d: invalid consumption", i)
		}

		data = data[consumed:]
	}

	if len(data) != 0 {
		t.Fatalf("%d unexpected bytes remaining", len(data))
	}
}

func TestParseFramePartialFinalMessage(t *testing.T) {
	txs := generator.Generate(3, 42)

	var data []byte

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	// Two complete frames and 12 bytes of the third.
	data = data[:100]

	for i := 0; i < 2; i++ {
		got, consumed, err := ParseFrame(data)

		if err != nil {
			t.Fatal(err)
		}

		if got != txs[i] {
			t.Fatalf("incorrect transaction at index %d", i)
		}

		data = data[consumed:]
	}

	_, consumed, err := ParseFrame(data)

	if !errors.Is(err, ErrIncompleteFrame) {
		t.Fatalf("unexpected error: %v", err)
	}

	if consumed != 0 || len(data) != 12 {
		t.Fatal("partial frame was consumed")
	}
}

func TestParseFrameBusinessValidation(t *testing.T) {
	original := sampleTransaction()
	original.Version = 0

	got, consumed, err := ParseFrame(Encode(original))

	if err != nil {
		t.Fatal(err)
	}

	if consumed != FrameSize || got != original {
		t.Fatal("incorrect structural parsing")
	}

	if !errors.Is(got.Validate(), transaction.ErrInvalidVersion) {
		t.Fatal("expected business validation failure")
	}
}

func TestParseFrameImmutability(t *testing.T) {
	txs := generator.Generate(10, 42)

	var data []byte

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	original := bytes.Clone(data)

	_, _, err := ParseFrame(data)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(data, original) {
		t.Fatal("parser modified input")
	}
}

func TestParseFrameAllocations(t *testing.T) {
	data := Encode(sampleTransaction())

	var tx transaction.Transaction
	var consumed int
	var err error

	allocs := testing.AllocsPerRun(1000, func() {
		tx, consumed, err = ParseFrame(data)
	})

	if err != nil {
		t.Fatal(err)
	}

	if tx != sampleTransaction() || consumed != FrameSize {
		t.Fatal("incorrect parser result")
	}

	t.Logf("Allocations per parse: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}
