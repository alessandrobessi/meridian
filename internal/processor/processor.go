package processor

import "github.com/alessandrobessi/meridian/internal/transaction"

type Result struct {
	Total          uint64
	Accepted       uint64
	Rejected       uint64
	Purchases      uint64
	PurchaseAmount int64
}

func Process(txs []transaction.Transaction) Result {
	var res Result

	res.Total = uint64(len(txs))

	for _, tx := range txs {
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
