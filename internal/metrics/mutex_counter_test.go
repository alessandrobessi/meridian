package metrics

import (
	"sync"
	"testing"
)

func TestMutexCounterZeroValue(t *testing.T) {
	var c MutexCounter

	if got := c.Value(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestMutexCounterInc(t *testing.T) {
	var c MutexCounter

	for range 1000 {
		c.Inc()
	}

	if got := c.Value(); got != 1000 {
		t.Fatalf("got %d, want 1000", got)
	}
}

func TestMutexCounterAdd(t *testing.T) {
	var c MutexCounter

	c.Add(100)
	c.Add(200)
	c.Add(300)

	if got := c.Value(); got != 600 {
		t.Fatalf("got %d, want 600", got)
	}
}

func TestMutexCounterConcurrentInc(t *testing.T) {
	const (
		workers    = 16
		increments = 100_000
	)

	var c MutexCounter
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

	if got := c.Value(); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestMutexCounterConcurrentAdd(t *testing.T) {
	const (
		workers    = 8
		iterations = 10_000
		amount     = 42
	)

	var c MutexCounter
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for range iterations {
				c.Add(amount)
			}
		})
	}

	wg.Wait()

	want := uint64(workers * iterations * amount)

	if got := c.Value(); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestMutexCounterConcurrentReadWrite(t *testing.T) {
	const (
		writers    = 4
		readers    = 4
		iterations = 10_000
	)

	var c MutexCounter
	var wg sync.WaitGroup

	for range writers {
		wg.Go(func() {
			for range iterations {
				c.Inc()
			}
		})
	}

	for range readers {
		wg.Go(func() {
			var previous uint64

			for range iterations {
				current := c.Value()

				if current < previous {
					t.Errorf(
						"counter decreased from %d to %d",
						previous,
						current,
					)
					return
				}

				previous = current
			}
		})
	}

	wg.Wait()

	want := uint64(writers * iterations)

	if got := c.Value(); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestMutexCounterMixedOperations(t *testing.T) {
	var c MutexCounter
	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			for range 1000 {
				c.Inc()
				c.Add(9)
			}
		})
	}

	wg.Wait()

	if got := c.Value(); got != 100_000 {
		t.Fatalf("got %d, want 100000", got)
	}
}

func TestMutexCounterAllocations(t *testing.T) {
	var c MutexCounter

	allocs := testing.AllocsPerRun(1000, func() {
		c.Inc()
	})

	if allocs != 0 {
		t.Fatalf("got %f allocations, want 0", allocs)
	}
}
