package metrics

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestChannelCounterZeroValue(t *testing.T) {
	c := NewChannelCounter(0)
	defer c.Close()

	if got := c.Value(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestChannelCounterInc(t *testing.T) {
	c := NewChannelCounter(16)
	defer c.Close()

	for range 1000 {
		c.Inc()
	}

	if got := c.Value(); got != 1000 {
		t.Fatalf("got %d, want 1000", got)
	}
}

func TestChannelCounterAdd(t *testing.T) {
	c := NewChannelCounter(128)
	defer c.Close()

	c.Add(100)
	c.Add(200)
	c.Add(300)

	if got := c.Value(); got != 600 {
		t.Fatalf("got %d, want 600", got)
	}
}

func TestChannelCounterCapacities(t *testing.T) {
	capacities := []int{-1, 0, 1, 16, 128, 1024}

	for _, capacity := range capacities {
		t.Run(fmt.Sprintf("capacity=%d", capacity),
			func(t *testing.T) {
				c := NewChannelCounter(capacity)
				defer c.Close()

				for range 10000 {
					c.Inc()
				}

				if got := c.Value(); got != 10000 {
					t.Fatalf("got %d, want 10000", got)
				}
			})
	}
}

func TestChannelCounterConcurrentInc(t *testing.T) {
	const (
		workers    = 8
		increments = 100_000
	)

	c := NewChannelCounter(128)
	defer c.Close()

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

func TestChannelCounterConcurrentReadWrite(t *testing.T) {
	const (
		writers    = 4
		readers    = 4
		iterations = 10000
	)

	c := NewChannelCounter(128)
	defer c.Close()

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

func TestChannelCounterReadAfterWrite(t *testing.T) {
	c := NewChannelCounter(1024)
	defer c.Close()

	for i := uint64(1); i <= 10000; i++ {
		c.Inc()

		if got := c.Value(); got != i {
			t.Fatalf("got %d, want %d", got, i)
		}
	}
}

func TestChannelCounterClose(t *testing.T) {
	c := NewChannelCounter(128)

	for range 1000 {
		c.Inc()
	}

	finished := make(chan struct{})

	go func() {
		c.Close()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not return")
	}
}
