package metrics

import (
	"sync"
	"testing"
)

func TestAtomicCounterZeroValue(t *testing.T) {
	var c AtomicCounter

	if got := c.Value(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestAtomicCounterInc(t *testing.T) {
	var c AtomicCounter

	for range 1000 {
		c.Inc()
	}

	if got := c.Value(); got != 1000 {
		t.Fatalf("got %d, want 1000", got)
	}
}

func TestAtomicCounterAdd(t *testing.T) {
	var c AtomicCounter

	c.Add(100)
	c.Add(200)
	c.Add(300)

	if got := c.Value(); got != 600 {
		t.Fatalf("got %d, want 600", got)
	}
}

func TestAtomicCounterConcurrentInc(t *testing.T) {
	const (
		workers    = 16
		increments = 100_000
	)

	var c AtomicCounter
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

func TestAtomicCounterConcurrentAdd(t *testing.T) {
	const (
		workers    = 8
		iterations = 10_000
		amount     = 42
	)

	var c AtomicCounter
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

func TestAtomicCounterConcurrentReadWrite(t *testing.T) {
	const (
		writers    = 4
		readers    = 4
		iterations = 10_000
	)

	var c AtomicCounter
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

func TestAtomicCounterMixedOperations(t *testing.T) {
	var c AtomicCounter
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

func TestAtomicCounterAllocations(t *testing.T) {
	var c AtomicCounter

	allocs := testing.AllocsPerRun(1000, func() {
		c.Inc()
	})

	if allocs != 0 {
		t.Fatalf("got %f allocations, want 0", allocs)
	}
}

func TestAtomicCounterReset(t *testing.T) {
	var c AtomicCounter

	c.Add(12345)

	previous := c.Reset()

	if previous != 12345 {
		t.Fatalf("got %d, want 12345", previous)
	}

	if got := c.Value(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestAtomicCounterResetZero(t *testing.T) {
	var c AtomicCounter

	if got := c.Reset(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestAtomicCounterRepeatedReset(t *testing.T) {
	var c AtomicCounter

	for i := range 1000 {
		c.Add(uint64(i))

		if got := c.Reset(); got != uint64(i) {
			t.Fatalf("got %d, want %d", got, i)
		}
	}
}

func TestAtomicCounterConcurrentReset(t *testing.T) {
	const (
		workers    = 8
		increments = 100_000
	)

	var c AtomicCounter
	var wg sync.WaitGroup

	done := make(chan struct{})
	collected := make(chan uint64, 1)

	go func() {
		var total uint64

		for {
			select {
			case <-done:
				total += c.Reset()
				collected <- total
				return
			default:
				total += c.Reset()
			}
		}
	}()

	for range workers {
		wg.Go(func() {
			for range increments {
				c.Inc()
			}
		})
	}

	wg.Wait()
	close(done)

	got := <-collected
	want := uint64(workers * increments)

	if got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
