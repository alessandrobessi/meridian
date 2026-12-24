package protocol

import (
	"github.com/alessandrobessi/meridian/internal/transaction"
)

const (
	LengthSize  = 4
	PayloadSize = 40
	FrameSize   = LengthSize + PayloadSize
)

func Encode(tx transaction.Transaction) []byte {
	buf := make([]byte, FrameSize)
	encodeFrame(buf, tx)
	return buf
}
