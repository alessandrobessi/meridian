package protocol

import (
	"encoding/binary"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

const (
	LengthSize  = 4
	PayloadSize = 40
	FrameSize   = LengthSize + PayloadSize
)

func Encode(tx transaction.Transaction) []byte {
	buf := make([]byte, FrameSize)

	binary.BigEndian.PutUint32(buf[0:4], PayloadSize)
	buf[4] = tx.Version
	buf[5] = byte(tx.Type)
	binary.BigEndian.PutUint16(buf[6:8], tx.Flags)
	binary.BigEndian.PutUint64(buf[8:16], tx.TransactionID)
	binary.BigEndian.PutUint64(buf[16:24], uint64(tx.Timestamp))
	binary.BigEndian.PutUint64(buf[24:32], uint64(tx.Amount))
	binary.BigEndian.PutUint16(buf[32:34], tx.Currency)
	binary.BigEndian.PutUint32(buf[34:38], tx.MerchantID)
	binary.BigEndian.PutUint32(buf[38:42], tx.TerminalID)
	binary.BigEndian.PutUint16(buf[42:44], tx.AcquirerID)
	return buf
}
