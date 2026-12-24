package protocol

import (
	"encoding/binary"
	"errors"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

var ErrIncompleteFrame = errors.New("incomplete frame")

func ParseFrame(data []byte) (transaction.Transaction, int, error) {

	if len(data) < LengthSize {
		return transaction.Transaction{}, 0, ErrIncompleteFrame
	}

	if binary.BigEndian.Uint32(data[0:4]) != PayloadSize {
		return transaction.Transaction{}, 0, ErrInvalidPayloadLength
	}

	if len(data) < FrameSize {
		return transaction.Transaction{}, 0, ErrIncompleteFrame
	}

	decoded, err := Decode(data[:FrameSize])
	if err != nil {
		return transaction.Transaction{}, 0, err
	}
	return decoded, FrameSize, nil

}
