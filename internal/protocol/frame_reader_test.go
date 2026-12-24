package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/iotest"
	"unsafe"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func TestFrameReaderValid(t *testing.T) {
	original := sampleTransaction()
	r := bytes.NewReader(Encode(original))

	fr := NewFrameReader(r)

	got, err := fr.ReadFrame()

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatalf("got %+v, want %+v", got, original)
	}
}

func TestFrameReaderConstructor(t *testing.T) {
	frame := Encode(sampleTransaction())
	r := bytes.NewReader(frame)

	fr := NewFrameReader(r)

	if fr == nil {
		t.Fatal("nil FrameReader")
	}

	if r.Len() != FrameSize {
		t.Fatal("constructor consumed input")
	}
}

func TestFrameReaderEmpty(t *testing.T) {
	fr := NewFrameReader(bytes.NewReader(nil))

	tx, err := fr.ReadFrame()

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	if tx != (transaction.Transaction{}) {
		t.Fatal("expected zero transaction")
	}
}

func TestFrameReaderTruncated(t *testing.T) {
	frame := Encode(sampleTransaction())

	for n := 1; n < FrameSize; n++ {
		fr := NewFrameReader(bytes.NewReader(frame[:n]))

		tx, err := fr.ReadFrame()

		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("n=%d: unexpected error: %v", n, err)
		}

		if tx != (transaction.Transaction{}) {
			t.Errorf("n=%d: expected zero transaction", n)
		}
	}
}

func TestFrameReaderInvalidLength(t *testing.T) {
	frame := Encode(sampleTransaction())

	binary.BigEndian.PutUint32(frame[:4], 100)

	r := bytes.NewReader(frame)
	fr := NewFrameReader(r)

	_, err := fr.ReadFrame()

	if !errors.Is(err, ErrInvalidPayloadLength) {
		t.Fatalf("unexpected error: %v", err)
	}

	if r.Len() != PayloadSize {
		t.Fatal("payload was consumed")
	}
}

func TestFrameReaderMultipleFrames(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	data := make([]byte, 0, len(txs)*FrameSize)

	for _, tx := range txs {
		data = AppendEncode(data, tx)
	}

	fr := NewFrameReader(bytes.NewReader(data))

	for i, original := range txs {
		got, err := fr.ReadFrame()

		if err != nil {
			t.Fatalf("index=%d: %v", i, err)
		}

		if got != original {
			t.Fatalf("index=%d: transaction mismatch", i)
		}
	}

	_, err := fr.ReadFrame()

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestFrameReaderFragmentedInput(t *testing.T) {
	original := sampleTransaction()

	r := iotest.OneByteReader(
		bytes.NewReader(Encode(original)),
	)

	fr := NewFrameReader(r)

	got, err := fr.ReadFrame()

	if err != nil {
		t.Fatal(err)
	}

	if got != original {
		t.Fatal("transaction mismatch")
	}
}

func TestFrameReaderIndependentInstances(t *testing.T) {
	a := sampleTransaction()
	b := sampleTransaction()

	b.TransactionID = 999
	b.Amount = 50000

	fr1 := NewFrameReader(bytes.NewReader(Encode(a)))
	fr2 := NewFrameReader(bytes.NewReader(Encode(b)))

	if &fr1.buf[0] == &fr2.buf[0] {
		t.Fatal("reader instances share storage")
	}

	got1, err := fr1.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}

	got2, err := fr2.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}

	if got1 != a || got2 != b {
		t.Fatal("reader independence violated")
	}
}

func TestFrameReaderUnderlyingError(t *testing.T) {
	expected := errors.New("simulated failure")

	fr := NewFrameReader(iotest.ErrReader(expected))

	_, err := fr.ReadFrame()

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func TestFrameReaderAllocations(t *testing.T) {
	original := sampleTransaction()
	frame := Encode(original)

	r := bytes.NewReader(frame)
	fr := NewFrameReader(r)

	var tx transaction.Transaction
	var err error

	allocs := testing.AllocsPerRun(1000, func() {
		r.Reset(frame)
		tx, err = fr.ReadFrame()
	})

	if err != nil {
		t.Fatal(err)
	}

	if tx != original {
		t.Fatal("transaction mismatch")
	}

	t.Logf("Allocations per frame: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}

func BenchmarkFrameReader(b *testing.B) {
	tx := sampleTransaction()
	frame := Encode(tx)

	r := bytes.NewReader(frame)
	fr := NewFrameReader(r)

	b.ReportAllocs()
	b.SetBytes(FrameSize)

	for b.Loop() {
		r.Reset(frame)

		_, err := fr.ReadFrame()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadFrame(b *testing.B) {
	tx := sampleTransaction()
	frame := Encode(tx)

	r := bytes.NewReader(frame)

	b.ReportAllocs()
	b.SetBytes(FrameSize)

	for b.Loop() {
		r.Reset(frame)

		_, err := ReadFrame(r)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestFrameReaderSize(t *testing.T) {
	var fr FrameReader

	t.Logf("Size: %d bytes", unsafe.Sizeof(fr))
	t.Logf("Alignment: %d bytes", unsafe.Alignof(fr))
}
