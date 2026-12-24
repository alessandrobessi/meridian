package protocol

import (
	"encoding/binary"
	"io"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

func ReadFrame(r io.Reader) (transaction.Transaction, error) {
	var buf [FrameSize]byte
	return readFrame(r, buf[:])
}

func readFrame(r io.Reader, buf []byte) (transaction.Transaction, error) {
	if _, err := io.ReadFull(r, buf[:LengthSize]); err != nil {
		return transaction.Transaction{}, err
	}

	if binary.BigEndian.Uint32(buf[:LengthSize]) != PayloadSize {
		return transaction.Transaction{}, ErrInvalidPayloadLength
	}

	if _, err := io.ReadFull(r, buf[LengthSize:]); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return transaction.Transaction{}, err
	}

	return Decode(buf)
}
