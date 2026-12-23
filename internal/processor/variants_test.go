package processor

import (
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func processByIndex(txs []transaction.Transaction) Result {
	var res Result
	res.Total = uint64(len(txs))

	for i := range txs {
		if err := txs[i].Validate(); err != nil {
			res.Rejected++
			continue
		}
		res.Accepted++

		if txs[i].Type == transaction.Purchase {
			res.Purchases++
			res.PurchaseAmount += txs[i].Amount
		}
	}

	return res
}

func processByPointer(txs []transaction.Transaction) Result {
	var res Result
	res.Total = uint64(len(txs))

	for i := range txs {
		tx := &txs[i]
		if err := tx.Validate(); err != nil {
			res.Rejected++
			continue
		}
		res.Accepted++

		if tx.Type == transaction.Purchase {
			res.Purchases++
			res.PurchaseAmount += tx.Amount
		}
	}

	return res
}

func BenchmarkProcessIndex(b *testing.B) {
	txs := generator.Generate(BenchmarkSize, BenchmarkSeed)

	b.ReportAllocs()
	b.SetBytes(int64(len(txs)) * 40)

	for b.Loop() {
		processByIndex(txs)
	}
}

func BenchmarkProcessPointer(b *testing.B) {
	txs := generator.Generate(BenchmarkSize, BenchmarkSeed)

	b.ReportAllocs()
	b.SetBytes(int64(len(txs)) * 40)

	for b.Loop() {
		processByPointer(txs)
	}
}
