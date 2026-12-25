package metrics

type UnsafeCounter struct {
	value uint64
}

func (c *UnsafeCounter) Inc() {
	c.value++
}

func (c *UnsafeCounter) Add(n uint64) {
	c.value += n
}

func (c *UnsafeCounter) Value() uint64 {
	return c.value
}
