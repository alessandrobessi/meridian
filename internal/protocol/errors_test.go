package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

func TestFrameErrorMessage(t *testing.T) {
	err := &FrameError{
		Offset: 4400,
		Err:    ErrInvalidPayloadLength,
	}

	want := "frame at offset 4400: invalid payload length"

	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
}

func TestFrameErrorIs(t *testing.T) {
	err := &FrameError{
		Offset: 44,
		Err:    ErrInvalidPayloadLength,
	}

	if !errors.Is(err, ErrInvalidPayloadLength) {
		t.Fatal("underlying error not preserved")
	}
}

func TestFrameErrorAs(t *testing.T) {
	var err error = &FrameError{
		Offset: 88,
		Err:    io.ErrUnexpectedEOF,
	}

	var frameErr *FrameError

	if !errors.As(err, &frameErr) {
		t.Fatal("expected FrameError")
	}

	if frameErr.Offset != 88 {
		t.Fatalf("unexpected offset: %d", frameErr.Offset)
	}
}

func TestFrameErrorUnwrap(t *testing.T) {
	err := &FrameError{
		Offset: 0,
		Err:    io.ErrUnexpectedEOF,
	}

	if errors.Unwrap(err) != io.ErrUnexpectedEOF {
		t.Fatal("incorrect underlying error")
	}
}

func TestFrameReaderErrorOffset(t *testing.T) {
	tx := sampleTransaction()

	var data []byte

	for i := 0; i < 3; i++ {
		data = AppendEncode(data, tx)
	}

	binary.BigEndian.PutUint32(
		data[2*FrameSize:],
		100,
	)

	fr := NewFrameReader(bytes.NewReader(data))

	for i := 0; i < 2; i++ {
		if _, err := fr.ReadFrame(); err != nil {
			t.Fatal(err)
		}
	}

	_, err := fr.ReadFrame()

	var frameErr *FrameError

	if !errors.As(err, &frameErr) {
		t.Fatal("expected FrameError")
	}

	if frameErr.Offset != 88 {
		t.Fatalf("expected offset 88, got %d", frameErr.Offset)
	}

	if !errors.Is(err, ErrInvalidPayloadLength) {
		t.Fatal("incorrect underlying error")
	}
}

func TestFrameReaderCleanEOF(t *testing.T) {
	fr := NewFrameReader(bytes.NewReader(nil))

	_, err := fr.ReadFrame()

	if err != io.EOF {
		t.Fatalf("expected unwrapped EOF, got %v", err)
	}
}

func TestFrameReaderTruncatedOffset(t *testing.T) {
	frame := Encode(sampleTransaction())

	data := append(frame, frame[:10]...)

	fr := NewFrameReader(bytes.NewReader(data))

	if _, err := fr.ReadFrame(); err != nil {
		t.Fatal(err)
	}

	_, err := fr.ReadFrame()

	var frameErr *FrameError

	if !errors.As(err, &frameErr) {
		t.Fatal("expected FrameError")
	}

	if frameErr.Offset != 44 {
		t.Fatalf("expected offset 44, got %d", frameErr.Offset)
	}

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("expected unexpected EOF")
	}
}

func TestFrameReaderWrappedIOError(t *testing.T) {
	original := errors.New("connection failure")

	fr := NewFrameReader(iotest.ErrReader(original))

	_, err := fr.ReadFrame()

	var frameErr *FrameError

	if !errors.As(err, &frameErr) {
		t.Fatal("expected FrameError")
	}

	if frameErr.Offset != 0 {
		t.Fatalf("unexpected offset: %d", frameErr.Offset)
	}

	if !errors.Is(err, original) {
		t.Fatal("original error lost")
	}
}
