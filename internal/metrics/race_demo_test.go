//go:build racedemo

package metrics

import (
	"sync"
	"testing"
)

func TestUnsafeCounterConcurrent(t *testing.T) {
	const (
		workers    = 4
		increments = 100_000
	)

	var c UnsafeCounter
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for range increments {
				c.Inc()
			}
		})
	}

	wg.Wait()

	want := uint64(workers * increments)
	got := c.Value()

	lost := int64(want) - int64(got)
	percentage := float64(lost) / float64(want) * 100

	t.Logf("Expected: %d", want)
	t.Logf("Observed: %d", got)
	t.Logf("Lost: %d (%.2f%%)", lost, percentage)

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
