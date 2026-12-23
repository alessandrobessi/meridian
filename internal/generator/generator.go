package generator

import (
	"math/rand/v2"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

const BaseTimestamp int64 = 1_798_761_600_000

func randomType(rng *rand.Rand) transaction.TransactionType {
	n := rng.Int32N(100)

	switch {
	case n < 70:
		return transaction.Purchase
	case n < 85:
		return transaction.Authorization
	case n < 93:
		return transaction.Refund
	case n < 98:
		return transaction.Reversal
	default:
		return transaction.BalanceInquiry
	}
}

// Generate returns n synthetic transactions using the supplied seed.
// Every 100th transaction has an invalid protocol version.
// For n <= 0, Generate returns an empty slice.
func Generate(n int, seed uint64) []transaction.Transaction {

	if n <= 0 {
		return []transaction.Transaction{}
	}

	rng := rand.New(rand.NewPCG(seed, seed+1))
	txs := make([]transaction.Transaction, n)
	for i := range txs {
		txs[i] = transaction.Transaction{
			Version:       transaction.ProtocolVersion,
			Type:          randomType(rng),
			Flags:         uint16(rng.IntN(32)),
			Currency:      transaction.CurrencyEUR,
			AcquirerID:    uint16(rng.IntN(100) + 1),
			MerchantID:    uint32(rng.IntN(10_000) + 1),
			TerminalID:    uint32(rng.IntN(100_000) + 1),
			TransactionID: uint64(i + 1), // Sequential IDs starting from 1
			Timestamp:     BaseTimestamp + int64(i),
			Amount:        rng.Int64N(1_000_000) + 1,
		}

		if txs[i].TransactionID%100 == 0 {
			txs[i].Version = 0
		}

		if txs[i].Type == transaction.BalanceInquiry {
			txs[i].Amount = 0
		}

	}

	return txs
}
