package metrics

import "sync/atomic"

type AtomicCounter struct {
	value atomic.Uint64
}

func (c *AtomicCounter) Inc() {
	c.value.Add(1)
}

func (c *AtomicCounter) Add(n uint64) {
	c.value.Add(n)
}

func (c *AtomicCounter) Value() uint64 {
	return c.value.Load()
}

func (c *AtomicCounter) Reset() uint64 {
	return c.value.Swap(0)
}
