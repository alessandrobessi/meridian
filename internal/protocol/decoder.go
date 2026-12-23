package protocol

import (
	"encoding/binary"
	"errors"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

var (
	ErrInvalidFrameSize     = errors.New("invalid frame size")
	ErrInvalidPayloadLength = errors.New("invalid payload length")
)

func Decode(data []byte) (transaction.Transaction, error) {
	if len(data) != FrameSize {
		return transaction.Transaction{}, ErrInvalidFrameSize
	}

	if binary.BigEndian.Uint32(data[0:4]) != PayloadSize {
		return transaction.Transaction{}, ErrInvalidPayloadLength
	}

	tx := transaction.Transaction{
		Version:       data[4],
		Type:          transaction.TransactionType(data[5]),
		Flags:         binary.BigEndian.Uint16(data[6:8]),
		TransactionID: binary.BigEndian.Uint64(data[8:16]),
		Timestamp:     int64(binary.BigEndian.Uint64(data[16:24])),
		Amount:        int64(binary.BigEndian.Uint64(data[24:32])),
		Currency:      binary.BigEndian.Uint16(data[32:34]),
		MerchantID:    binary.BigEndian.Uint32(data[34:38]),
		TerminalID:    binary.BigEndian.Uint32(data[38:42]),
		AcquirerID:    binary.BigEndian.Uint16(data[42:44]),
	}

	return tx, nil
}
