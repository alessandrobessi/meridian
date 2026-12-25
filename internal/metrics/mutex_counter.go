package metrics

import "sync"

type MutexCounter struct {
	mu    sync.Mutex
	value uint64
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *MutexCounter) Add(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += n
}

func (c *MutexCounter) Value() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}
