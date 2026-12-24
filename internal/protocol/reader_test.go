package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"
	"testing/iotest"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func TestReadFrameValid(t *testing.T) {
	original := sampleTransaction()
	r := bytes.NewReader(Encode(original))

	got, err := ReadFrame(r)

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatalf("got %+v, want %+v", got, original)
	}

	if r.Len() != 0 {
		t.Fatal("unexpected remaining bytes")
	}
}

func TestReadFrameEmpty(t *testing.T) {
	r := bytes.NewReader(nil)

	tx, err := ReadFrame(r)

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	if tx != (transaction.Transaction{}) {
		t.Fatal("expected zero transaction")
	}
}

func TestReadFrameIncompletePrefix(t *testing.T) {
	frame := Encode(sampleTransaction())

	for n := 1; n < LengthSize; n++ {
		r := bytes.NewReader(frame[:n])

		tx, err := ReadFrame(r)

		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("n=%d: unexpected error: %v", n, err)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("n=%d: expected zero transaction", n)
		}
	}
}

func TestReadFrameMissingPayload(t *testing.T) {
	frame := Encode(sampleTransaction())
	r := bytes.NewReader(frame[:LengthSize])

	_, err := ReadFrame(r)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected unexpected EOF, got %v", err)
	}
}

func TestReadFrameIncompletePayload(t *testing.T) {
	frame := Encode(sampleTransaction())

	for n := LengthSize + 1; n < FrameSize; n++ {
		r := bytes.NewReader(frame[:n])

		tx, err := ReadFrame(r)

		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("n=%d: unexpected error: %v", n, err)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("n=%d: expected zero transaction", n)
		}
	}
}

func TestReadFrameInvalidLength(t *testing.T) {
	lengths := []uint32{
		0, 1, 39, 41, 44, 1024, math.MaxUint32,
	}

	for _, length := range lengths {
		frame := Encode(sampleTransaction())

		binary.BigEndian.PutUint32(frame[:4], length)

		r := bytes.NewReader(frame)

		_, err := ReadFrame(r)

		if !errors.Is(err, ErrInvalidPayloadLength) {
			t.Errorf(
				"length=%d: unexpected error: %v",
				length, err,
			)
		}

		if r.Len() != PayloadSize {
			t.Errorf(
				"length=%d: reader consumed payload",
				length,
			)
		}
	}
}

func TestReadFrameMultiple(t *testing.T) {
	txs := generator.Generate(1000, 42)

	var data []byte

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	r := bytes.NewReader(data)

	for i, original := range txs {
		got, err := ReadFrame(r)

		if err != nil {
			t.Fatalf("index=%d: %v", i, err)
		}

		if got != original {
			t.Fatalf("index=%d: transaction mismatch", i)
		}
	}

	_, err := ReadFrame(r)

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestReadFrameOneByteAtATime(t *testing.T) {
	original := sampleTransaction()

	r := iotest.OneByteReader(
		bytes.NewReader(Encode(original)),
	)

	got, err := ReadFrame(r)

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatal("transaction mismatch")
	}
}

func TestReadFrameHalfReader(t *testing.T) {
	original := sampleTransaction()

	r := iotest.HalfReader(
		bytes.NewReader(Encode(original)),
	)

	got, err := ReadFrame(r)

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatal("transaction mismatch")
	}
}

func TestReadFrameDataAndEOF(t *testing.T) {
	original := sampleTransaction()

	r := iotest.DataErrReader(
		bytes.NewReader(Encode(original)),
	)

	got, err := ReadFrame(r)

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatal("transaction mismatch")
	}

	_, err = ReadFrame(r)

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestReadFrameTruncatedFinalFrame(t *testing.T) {
	txs := generator.Generate(3, 42)

	var data []byte

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	r := bytes.NewReader(data[:100])

	for i := 0; i < 2; i++ {
		got, err := ReadFrame(r)

		if err != nil {
			t.Fatal(err)
		}

		if got != txs[i] {
			t.Fatalf("index=%d: transaction mismatch", i)
		}
	}

	_, err := ReadFrame(r)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected unexpected EOF, got %v", err)
	}
}

func TestReadFrameUnderlyingError(t *testing.T) {
	expected := errors.New("simulated connection failure")

	r := iotest.ErrReader(expected)

	_, err := ReadFrame(r)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func TestReadFramePayloadError(t *testing.T) {
	expected := errors.New("simulated payload failure")

	frame := Encode(sampleTransaction())

	r := io.MultiReader(
		bytes.NewReader(frame[:10]),
		iotest.ErrReader(expected),
	)

	_, err := ReadFrame(r)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func TestReadFrameBusinessValidation(t *testing.T) {
	original := sampleTransaction()
	original.Version = 0

	r := bytes.NewReader(Encode(original))

	got, err := ReadFrame(r)

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatal("transaction mismatch")
	}

	if !errors.Is(got.Validate(), transaction.ErrInvalidVersion) {
		t.Fatal("expected business validation failure")
	}
}
