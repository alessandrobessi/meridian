package transaction

import (
	"errors"
	"testing"
)

func TestTransactionTypeValues(t *testing.T) {
	tests := []struct {
		typ  TransactionType
		want uint8
	}{
		{Purchase, 1},
		{Authorization, 2},
		{Refund, 3},
		{Reversal, 4},
		{BalanceInquiry, 5},
	}

	for _, tt := range tests {
		if uint8(tt.typ) != tt.want {
			t.Errorf("got %d, want %d", tt.typ, tt.want)
		}
	}
}

func validTransaction() Transaction {
	return Transaction{
		Version:       1,
		Type:          Purchase,
		Flags:         0,
		TransactionID: 1000001,
		Timestamp:     1798761600000,
		Amount:        12599,
		Currency:      978,
		MerchantID:    78231,
		TerminalID:    1024,
		AcquirerID:    42,
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Transaction)
		want   error
	}{
		{
			"valid purchase",
			func(tx *Transaction) {},
			nil,
		},
		{
			"valid authorization",
			func(tx *Transaction) { tx.Type = Authorization },
			nil,
		},
		{
			"valid refund",
			func(tx *Transaction) { tx.Type = Refund },
			nil,
		},
		{
			"valid reversal",
			func(tx *Transaction) { tx.Type = Reversal },
			nil,
		},
		{
			"valid balance inquiry",
			func(tx *Transaction) {
				tx.Type = BalanceInquiry
				tx.Amount = 0
			},
			nil,
		},
		{
			"invalid version",
			func(tx *Transaction) { tx.Version = 2 },
			ErrInvalidVersion,
		},
		{
			"zero type",
			func(tx *Transaction) { tx.Type = 0 },
			ErrInvalidType,
		},
		{
			"unknown type",
			func(tx *Transaction) { tx.Type = 6 },
			ErrInvalidType,
		},
		{
			"all permitted flags",
			func(tx *Transaction) { tx.Flags = 31 },
			nil,
		},
		{
			"reserved flag",
			func(tx *Transaction) { tx.Flags = 32 },
			ErrInvalidFlags,
		},
		{
			"highest reserved flag",
			func(tx *Transaction) { tx.Flags = 0x8000 },
			ErrInvalidFlags,
		},
		{
			"zero transaction ID",
			func(tx *Transaction) { tx.TransactionID = 0 },
			ErrInvalidTransactionID,
		},
		{
			"zero timestamp",
			func(tx *Transaction) { tx.Timestamp = 0 },
			ErrInvalidTimestamp,
		},
		{
			"negative timestamp",
			func(tx *Transaction) { tx.Timestamp = -1 },
			ErrInvalidTimestamp,
		},
		{
			"negative amount",
			func(tx *Transaction) { tx.Amount = -100 },
			ErrInvalidAmount,
		},
		{
			"zero purchase amount",
			func(tx *Transaction) { tx.Amount = 0 },
			ErrInvalidAmount,
		},
		{
			"nonzero balance inquiry",
			func(tx *Transaction) { tx.Type = BalanceInquiry },
			ErrInvalidAmount,
		},
		{
			"unsupported currency",
			func(tx *Transaction) { tx.Currency = 840 },
			ErrInvalidCurrency,
		},
		{
			"zero merchant ID",
			func(tx *Transaction) { tx.MerchantID = 0 },
			ErrInvalidMerchantID,
		},
		{
			"zero terminal ID",
			func(tx *Transaction) { tx.TerminalID = 0 },
			ErrInvalidTerminalID,
		},
		{
			"zero acquirer ID",
			func(tx *Transaction) { tx.AcquirerID = 0 },
			ErrInvalidAcquirerID,
		},
		{
			"multiple errors return first",
			func(tx *Transaction) {
				tx.Version = 0
				tx.Amount = -1
			},
			ErrInvalidVersion,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := validTransaction()
			tt.modify(&tx)

			before := tx
			err := tx.Validate()

			if !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}

			if tx != before {
				t.Error("Validate modified the transaction")
			}
		})
	}
}
