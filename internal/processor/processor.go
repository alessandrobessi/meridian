package processor

import "github.com/alessandrobessi/meridian/internal/transaction"

type Result struct {
	Total          uint64
	Accepted       uint64
	Rejected       uint64
	Purchases      uint64
	PurchaseAmount int64
}

func (r *Result) Merge(other Result) {
	r.Accepted += other.Accepted
	r.Total += other.Total
	r.Purchases += other.Purchases
	r.PurchaseAmount += other.PurchaseAmount
	r.Rejected += other.Rejected
}

func (r *Result) Add(tx transaction.Transaction) {
	r.accumulate(tx)
}

func (r *Result) accumulate(tx transaction.Transaction) {
	r.Total++

	if err := tx.Validate(); err != nil {
		r.Rejected++
		return
	}
	r.Accepted++

	if tx.Type == transaction.Purchase {
		r.Purchases++
		r.PurchaseAmount += tx.Amount
	}
}

func Process(txs []transaction.Transaction) Result {
	var res Result

	for _, tx := range txs {
		res.accumulate(tx)
	}

	return res
}
