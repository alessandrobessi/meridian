package pipeline

import (
	"github.com/alessandrobessi/meridian/internal/processor"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func produce(txs []transaction.Transaction, out chan<- transaction.Transaction) {
	defer close(out)

	for _, tx := range txs {
		out <- tx
	}
}

func consume(in <-chan transaction.Transaction) processor.Result {
	var result processor.Result

	for tx := range in {
		result.Add(tx)
	}

	return result
}

func Run(txs []transaction.Transaction, capacity int) processor.Result {
	ch := make(chan transaction.Transaction, max(0, capacity))
	go produce(txs, ch)

	return consume(ch)
}
