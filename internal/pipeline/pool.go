package pipeline

import (
	"sync"

	"github.com/alessandrobessi/meridian/internal/processor"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

// RunPool distributes transactions across concurrent workers.
// It returns one partial result per worker.
// Worker counts below one are normalized to one.
// Negative channel capacities are normalized to zero.
func RunPool(
	txs []transaction.Transaction,
	workers int,
	capacity int,
) []processor.Result {
	workers = max(1, workers)
	capacity = max(0, capacity)

	jobs := make(chan transaction.Transaction, capacity)
	results := make([]processor.Result, workers)

	var wg sync.WaitGroup

	go produce(txs, jobs)

	for i := range workers {
		wg.Go(func() {
			results[i] = consume(jobs)
		})
	}

	wg.Wait()

	return results
}
