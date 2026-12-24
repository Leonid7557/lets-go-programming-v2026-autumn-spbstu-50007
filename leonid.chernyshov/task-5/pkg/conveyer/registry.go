package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	in, out := c.ensureChannel(input), c.ensureChannel(output)
	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	in := c.ensureChannels(inputs)
	out := c.ensureChannel(output)
	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	in := c.ensureChannel(input)
	out := c.ensureChannels(outputs)
	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) ensureChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.bufSize)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) ensureChannels(names []string) []chan string {
	result := make([]chan string, len(names))

	for i, name := range names {
		result[i] = c.ensureChannel(name)
	}

	return result
}
