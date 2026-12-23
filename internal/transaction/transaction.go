package transaction

import "errors"

const (
	ProtocolVersion uint8  = 1
	AllowedFlags    uint16 = 0x001F
	CurrencyEUR     uint16 = 978
)

var (
	ErrInvalidVersion       = errors.New("invalid version")
	ErrInvalidType          = errors.New("invalid transaction type")
	ErrInvalidFlags         = errors.New("invalid flags")
	ErrInvalidTransactionID = errors.New("invalid transaction ID")
	ErrInvalidTimestamp     = errors.New("invalid timestamp")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrInvalidCurrency      = errors.New("invalid currency")
	ErrInvalidMerchantID    = errors.New("invalid merchant ID")
	ErrInvalidTerminalID    = errors.New("invalid terminal ID")
	ErrInvalidAcquirerID    = errors.New("invalid acquirer ID")
)

type Transaction struct {
	Version       uint8
	Type          TransactionType
	Flags         uint16
	Currency      uint16
	AcquirerID    uint16
	MerchantID    uint32
	TerminalID    uint32
	TransactionID uint64
	Timestamp     int64
	Amount        int64
}

type TransactionType uint8

const (
	Purchase       TransactionType = 1
	Authorization  TransactionType = 2
	Refund         TransactionType = 3
	Reversal       TransactionType = 4
	BalanceInquiry TransactionType = 5
)

func (t Transaction) Validate() error {
	if t.Version != ProtocolVersion {
		return ErrInvalidVersion
	}
	if t.Type < Purchase || t.Type > BalanceInquiry {
		return ErrInvalidType
	}
	if t.Flags&^AllowedFlags != 0 {
		return ErrInvalidFlags
	}
	if t.TransactionID == 0 {
		return ErrInvalidTransactionID
	}
	if t.Timestamp <= 0 {
		return ErrInvalidTimestamp
	}
	if t.Amount <= 0 && t.Type != BalanceInquiry {
		return ErrInvalidAmount
	}
	if t.Amount != 0 && t.Type == BalanceInquiry {
		return ErrInvalidAmount
	}
	if t.Currency != CurrencyEUR {
		return ErrInvalidCurrency
	}
	if t.MerchantID == 0 {
		return ErrInvalidMerchantID
	}
	if t.TerminalID == 0 {
		return ErrInvalidTerminalID
	}
	if t.AcquirerID == 0 {
		return ErrInvalidAcquirerID
	}

	return nil
}
