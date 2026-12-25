package pipeline

import (
	"sync"

	"github.com/alessandrobessi/meridian/internal/processor"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func RunFanIn(
	txs []transaction.Transaction,
	workers int,
	capacity int,
) processor.Result {

	workers = max(1, workers)
	capacity = max(0, capacity)

	jobs := make(chan transaction.Transaction, capacity)
	results := make(chan processor.Result)

	var wg sync.WaitGroup

	go produce(txs, jobs)

	for range workers {
		wg.Go(func() {
			results <- consume(jobs)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var total processor.Result
	for result := range results {
		total.Merge(result)
	}
	return total
}
