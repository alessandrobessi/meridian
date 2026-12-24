package protocol

import (
	"io"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

// FrameReader reads MBP v1 frames from an io.Reader.
// It reuses an internal buffer across consecutive reads.
// A FrameReader is not safe for concurrent use.
type FrameReader struct {
	r   io.Reader
	buf [FrameSize]byte
}

func NewFrameReader(r io.Reader) *FrameReader {
	return &FrameReader{r: r}
}

func (fr *FrameReader) ReadFrame() (transaction.Transaction, error) {
	return readFrame(fr.r, fr.buf[:])
}
