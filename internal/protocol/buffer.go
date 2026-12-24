package protocol

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

var ErrBufferTooSmall = errors.New("buffer too small")

func encodeFrame(dst []byte, tx transaction.Transaction) {

	binary.BigEndian.PutUint32(dst[0:4], PayloadSize)
	dst[4] = tx.Version
	dst[5] = byte(tx.Type)
	binary.BigEndian.PutUint16(dst[6:8], tx.Flags)
	binary.BigEndian.PutUint64(dst[8:16], tx.TransactionID)
	binary.BigEndian.PutUint64(dst[16:24], uint64(tx.Timestamp))
	binary.BigEndian.PutUint64(dst[24:32], uint64(tx.Amount))
	binary.BigEndian.PutUint16(dst[32:34], tx.Currency)
	binary.BigEndian.PutUint32(dst[34:38], tx.MerchantID)
	binary.BigEndian.PutUint32(dst[38:42], tx.TerminalID)
	binary.BigEndian.PutUint16(dst[42:44], tx.AcquirerID)

}

func EncodeInto(dst []byte, tx transaction.Transaction) error {
	if len(dst) < FrameSize {
		return ErrBufferTooSmall
	}
	encodeFrame(dst, tx)
	return nil
}

func AppendEncode(dst []byte, tx transaction.Transaction) []byte {

	start := len(dst)
	dst = slices.Grow(dst, FrameSize)
	dst = dst[:start+FrameSize]
	encodeFrame(dst[start:], tx)

	return dst
}
