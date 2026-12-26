package metrics

type command struct {
	amount   uint64
	response chan uint64
}

type ChannelCounter struct {
	commands chan command
	stopped  chan struct{}
}

func NewChannelCounter(capacity int) *ChannelCounter {
	c := &ChannelCounter{
		commands: make(chan command, max(0, capacity)),
		stopped:  make(chan struct{}),
	}

	go c.run()

	return c
}

func (c *ChannelCounter) run() {
	defer close(c.stopped)

	var value uint64

	for cmd := range c.commands {
		if cmd.response != nil {
			cmd.response <- value
			continue
		}

		value += cmd.amount
	}
}

func (c *ChannelCounter) Inc() {
	c.Add(1)
}

func (c *ChannelCounter) Add(n uint64) {
	c.commands <- command{
		amount: n,
	}
}

func (c *ChannelCounter) Value() uint64 {
	response := make(chan uint64)

	c.commands <- command{
		response: response,
	}

	return <-response
}

func (c *ChannelCounter) Close() {
	close(c.commands)
	<-c.stopped
}
