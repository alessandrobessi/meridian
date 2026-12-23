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

func TestDecodeGoldenVector(t *testing.T) {
	frame := []byte{
		0x00, 0x00, 0x00, 0x28,
		0x01, 0x01, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x31, 0x37,
		0x03, 0xD2,
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x01,
	}

	got, err := Decode(frame)

	if err != nil {
		t.Fatal(err)
	}

	want := sampleTransaction()

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDecodeInvalidFrameSize(t *testing.T) {
	sizes := []int{
		0, 1, 2, 3, 4, 8, 16, 32,
		39, 40, 41, 42, 43, 45, 88, 1024,
	}

	for _, size := range sizes {
		data := make([]byte, size)

		tx, err := Decode(data)

		if !errors.Is(err, ErrInvalidFrameSize) {
			t.Errorf(
				"size=%d: expected ErrInvalidFrameSize, got %v",
				size, err,
			)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("size=%d: expected zero transaction", size)
		}
	}
}

func TestDecodeNil(t *testing.T) {
	tx, err := Decode(nil)

	if !errors.Is(err, ErrInvalidFrameSize) {
		t.Fatalf("unexpected error: %v", err)
	}

	if tx != (transaction.Transaction{}) {
		t.Fatal("expected zero transaction")
	}
}

func TestDecodeInvalidPayloadLength(t *testing.T) {
	lengths := []uint32{
		0, 1, 39, 41, 44, 100, math.MaxUint32,
	}

	for _, length := range lengths {
		frame := Encode(sampleTransaction())

		binary.BigEndian.PutUint32(frame[0:4], length)

		tx, err := Decode(frame)

		if !errors.Is(err, ErrInvalidPayloadLength) {
			t.Errorf(
				"length=%d: unexpected error: %v",
				length, err,
			)
		}

		if tx != (transaction.Transaction{}) {
			t.Error("expected zero transaction")
		}
	}
}

func TestDecodeZeroTransaction(t *testing.T) {
	original := transaction.Transaction{}

	decoded, err := Decode(Encode(original))

	if err != nil {
		t.Fatal(err)
	}

	if decoded != original {
		t.Fatalf("unexpected result: %+v", decoded)
	}
}

func TestDecodeNegativeAmounts(t *testing.T) {
	amounts := []int64{
		-1,
		-100,
		-12599,
		math.MinInt64,
		math.MaxInt64,
	}

	for _, amount := range amounts {
		original := sampleTransaction()
		original.Amount = amount

		decoded, err := Decode(Encode(original))

		if err != nil {
			t.Fatal(err)
		}

		if decoded.Amount != amount {
			t.Errorf(
				"expected %d, got %d",
				amount, decoded.Amount,
			)
		}
	}
}

func TestDecodeIntegerBoundaries(t *testing.T) {
	original := transaction.Transaction{
		Version:       math.MaxUint8,
		Type:          transaction.TransactionType(math.MaxUint8),
		Flags:         math.MaxUint16,
		TransactionID: math.MaxUint64,
		Timestamp:     math.MinInt64,
		Amount:        math.MaxInt64,
		Currency:      math.MaxUint16,
		MerchantID:    math.MaxUint32,
		TerminalID:    math.MaxUint32,
		AcquirerID:    math.MaxUint16,
	}

	decoded, err := Decode(Encode(original))

	if err != nil {
		t.Fatal(err)
	}

	if decoded != original {
		t.Fatalf("got %+v, want %+v", decoded, original)
	}
}

func TestDecodeBusinessValidation(t *testing.T) {
	original := sampleTransaction()
	original.Version = 0

	decoded, err := Decode(Encode(original))

	if err != nil {
		t.Fatalf("unexpected decoding failure: %v", err)
	}

	if !errors.Is(decoded.Validate(), transaction.ErrInvalidVersion) {
		t.Fatal("expected business validation failure")
	}
}

func TestDecodeImmutability(t *testing.T) {
	frame := Encode(sampleTransaction())
	original := bytes.Clone(frame)

	_, err := Decode(frame)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(frame, original) {
		t.Fatal("decoder modified the input")
	}
}

func TestDecodeBufferIndependence(t *testing.T) {
	original := sampleTransaction()
	frame := Encode(original)

	decoded, err := Decode(frame)

	if err != nil {
		t.Fatal(err)
	}

	clear(frame)

	if decoded != original {
		t.Fatal("decoded transaction depends on input buffer")
	}
}

func TestRoundTrip(t *testing.T) {
	txs := generator.Generate(100_000, 42)

	for _, original := range txs {
		frame := Encode(original)

		decoded, err := Decode(frame)

		if err != nil {
			t.Fatalf(
				"ID=%d: %v",
				original.TransactionID, err,
			)
		}

		if decoded != original {
			t.Fatalf(
				"ID=%d: round-trip mismatch\ngot: %+v\nwant: %+v",
				original.TransactionID,
				decoded,
				original,
			)
		}
	}
}

func TestDecodeAllocations(t *testing.T) {
	frame := Encode(sampleTransaction())

	var decoded transaction.Transaction
	var err error

	allocs := testing.AllocsPerRun(1000, func() {
		decoded, err = Decode(frame)
	})

	if err != nil {
		t.Fatal(err)
	}

	if decoded != sampleTransaction() {
		t.Fatal("incorrect decoded transaction")
	}

	t.Logf("Allocations per decode: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}
