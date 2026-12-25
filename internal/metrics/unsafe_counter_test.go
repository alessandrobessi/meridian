package metrics

import "testing"

func TestUnsafeCounterZeroValue(t *testing.T) {
	var c UnsafeCounter

	if got := c.Value(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestUnsafeCounterInc(t *testing.T) {
	var c UnsafeCounter

	for range 1000 {
		c.Inc()
	}

	if got := c.Value(); got != 1000 {
		t.Fatalf("got %d, want 1000", got)
	}
}

func TestUnsafeCounterAdd(t *testing.T) {
	var c UnsafeCounter

	c.Add(100)
	c.Add(200)
	c.Add(300)

	if got := c.Value(); got != 600 {
		t.Fatalf("got %d, want 600", got)
	}
}

func TestUnsafeCounterMixed(t *testing.T) {
	var c UnsafeCounter

	c.Inc()
	c.Add(100)
	c.Inc()

	if got := c.Value(); got != 102 {
		t.Fatalf("got %d, want 102", got)
	}
}

func TestUnsafeCounterAllocations(t *testing.T) {
	var c UnsafeCounter

	allocs := testing.AllocsPerRun(1000, func() {
		c.Inc()
	})

	if allocs != 0 {
		t.Fatalf("got %f allocations, want 0", allocs)
	}
}
