package protocol

import (
	"io"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

// FrameReader reads MBP v1 frames from an io.Reader.
// It reuses an internal buffer across consecutive reads.
// A FrameReader is not safe for concurrent use.
type FrameReader struct {
	r      io.Reader
	buf    [FrameSize]byte
	offset int64
}

func NewFrameReader(r io.Reader) *FrameReader {
	return &FrameReader{r: r}
}

func (fr *FrameReader) ReadFrame() (transaction.Transaction, error) {
	tx, err := readFrame(fr.r, fr.buf[:])

	if err == io.EOF {
		return transaction.Transaction{}, io.EOF
	}

	if err != nil {
		return transaction.Transaction{}, &FrameError{Offset: fr.offset, Err: err}
	}

	fr.offset += FrameSize

	return tx, nil
}
