package protocol

import (
	"bytes"
	"errors"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
)

func TestEncodeInto(t *testing.T) {
	tx := sampleTransaction()

	dst := make([]byte, FrameSize)

	err := EncodeInto(dst, tx)
	if err != nil {
		t.Fatal(err)
	}

	expected := Encode(tx)

	if !bytes.Equal(dst, expected) {
		t.Fatalf("got % X, want % X", dst, expected)
	}
}

func TestEncodeIntoSmallBuffer(t *testing.T) {
	tx := sampleTransaction()

	buffers := [][]byte{
		nil,
		make([]byte, 0),
		make([]byte, 0, FrameSize),
		make([]byte, 1),
		make([]byte, 20),
		make([]byte, FrameSize-1),
	}

	for _, dst := range buffers {
		err := EncodeInto(dst, tx)

		if !errors.Is(err, ErrBufferTooSmall) {
			t.Errorf(
				"len=%d cap=%d: unexpected error: %v",
				len(dst), cap(dst), err,
			)
		}
	}
}

func TestEncodeIntoErrorPreservesBuffer(t *testing.T) {
	tx := sampleTransaction()

	dst := bytes.Repeat([]byte{0xFF}, FrameSize-1)
	original := bytes.Clone(dst)

	err := EncodeInto(dst, tx)

	if !errors.Is(err, ErrBufferTooSmall) {
		t.Fatal("expected ErrBufferTooSmall")
	}

	if !bytes.Equal(dst, original) {
		t.Fatal("destination modified on failure")
	}
}

func TestEncodeIntoPreservesSuffix(t *testing.T) {
	tx := sampleTransaction()

	dst := bytes.Repeat([]byte{0xAA}, 100)
	suffix := bytes.Clone(dst[FrameSize:])

	if err := EncodeInto(dst, tx); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(dst[:FrameSize], Encode(tx)) {
		t.Fatal("incorrect frame")
	}

	if !bytes.Equal(dst[FrameSize:], suffix) {
		t.Fatal("suffix modified")
	}
}

func TestEncodeIntoReuse(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	dst := make([]byte, FrameSize)

	for _, tx := range txs {
		if err := EncodeInto(dst, tx); err != nil {
			t.Fatal(err)
		}

		decoded, err := Decode(dst)
		if err != nil {
			t.Fatal(err)
		}

		if decoded != tx {
			t.Fatalf("mismatch for ID %d", tx.TransactionID)
		}
	}
}

func TestAppendEncodeNil(t *testing.T) {
	tx := sampleTransaction()

	got := AppendEncode(nil, tx)

	if !bytes.Equal(got, Encode(tx)) {
		t.Fatal("incorrect encoding into nil slice")
	}
}

func TestAppendEncodePreservesPrefix(t *testing.T) {
	tx := sampleTransaction()

	prefix := []byte{0xAA, 0xBB, 0xCC}
	original := bytes.Clone(prefix)

	got := AppendEncode(prefix, tx)

	if len(got) != len(original)+FrameSize {
		t.Fatal("incorrect resulting length")
	}

	if !bytes.Equal(got[:len(original)], original) {
		t.Fatal("prefix modified")
	}

	if !bytes.Equal(got[len(original):], Encode(tx)) {
		t.Fatal("incorrect appended frame")
	}
}

func TestAppendEncodeReuseCapacity(t *testing.T) {
	tx := sampleTransaction()

	dst := make([]byte, 0, FrameSize)

	original := &dst[:cap(dst)][0]

	got := AppendEncode(dst, tx)

	if &got[0] != original {
		t.Fatal("backing array was unnecessarily replaced")
	}

	if len(got) != FrameSize {
		t.Fatal("incorrect resulting length")
	}
}

func TestAppendEncodeMultipleFrames(t *testing.T) {
	txs := generator.Generate(1000, 42)

	dst := make([]byte, 0, len(txs)*FrameSize)

	for _, tx := range txs {
		dst = AppendEncode(dst, tx)
	}

	if len(dst) != len(txs)*FrameSize {
		t.Fatal("incorrect total buffer length")
	}

	for i, original := range txs {
		start := i * FrameSize
		end := start + FrameSize

		decoded, err := Decode(dst[start:end])

		if err != nil {
			t.Fatal(err)
		}

		if decoded != original {
			t.Fatalf("mismatch at index %d", i)
		}
	}
}

func TestAppendEncodeGrowth(t *testing.T) {
	txs := generator.Generate(1000, 42)

	var dst []byte

	for _, tx := range txs {
		dst = AppendEncode(dst, tx)
	}

	for i, original := range txs {
		start := i * FrameSize
		end := start + FrameSize

		decoded, err := Decode(dst[start:end])

		if err != nil {
			t.Fatal(err)
		}

		if decoded != original {
			t.Fatalf("mismatch at index %d", i)
		}
	}
}

func TestEncodeIntoAllocations(t *testing.T) {
	tx := sampleTransaction()
	dst := make([]byte, FrameSize)

	var err error

	allocs := testing.AllocsPerRun(1000, func() {
		err = EncodeInto(dst, tx)
	})

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("EncodeInto allocations: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}

func TestAppendEncodeAllocations(t *testing.T) {
	tx := sampleTransaction()
	dst := make([]byte, 0, FrameSize)

	allocs := testing.AllocsPerRun(1000, func() {
		dst = AppendEncode(dst[:0], tx)
	})

	if len(dst) != FrameSize {
		t.Fatal("incorrect resulting length")
	}

	t.Logf("AppendEncode allocations: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}

func BenchmarkAppendBatch(b *testing.B) {
	txs := generator.Generate(1000, 42)

	b.ReportAllocs()

	for b.Loop() {
		var dst []byte

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}

func BenchmarkAppendBatchPreallocated(b *testing.B) {
	txs := generator.Generate(1000, 42)

	b.ReportAllocs()

	for b.Loop() {
		dst := make([]byte, 0, len(txs)*FrameSize)

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}

func BenchmarkAppendBatchReuse(b *testing.B) {
	txs := generator.Generate(1000, 42)

	dst := make([]byte, 0, len(txs)*FrameSize)

	b.ReportAllocs()

	for b.Loop() {
		dst = dst[:0]

		for _, tx := range txs {
			dst = AppendEncode(dst, tx)
		}
	}
}
