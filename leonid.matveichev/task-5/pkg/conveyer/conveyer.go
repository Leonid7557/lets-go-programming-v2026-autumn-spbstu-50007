package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

var (
	errAlreadyRun = errors.New("conveyer already started")
	errStopped    = errors.New("conveyer stopped")
	errNotFound   = errors.New("chan not found")
)

type Conveyer struct {
	mu       sync.Mutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	stop     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.stop = make(chan struct{})

	return pipeline
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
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

	if c.started {
		return
	}

	in, out := c.namedChannels(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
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

	if c.started {
		return
	}

	in, out := c.channel(input), c.namedChannels(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) namedChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}

	c.started = true
	c.mu.Unlock()

	workers, ctx := errgroup.WithContext(ctx)
	for _, handler := range c.handlers {
		workers.Go(func() error {
			return handler(ctx)
		})
	}

	<-ctx.Done()

	c.mu.Lock()
	close(c.stop)
	c.mu.Unlock()

	err := workers.Wait()
	c.senders.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	if err != nil {
		return fmt.Errorf("conveyer handler: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()

	channel, ok := c.channels[input]
	if !ok {
		c.mu.Unlock()

		return fmt.Errorf("%w: %q", errNotFound, input)
	}

	select {
	case <-c.stop:
		c.mu.Unlock()

		return errStopped
	default:
	}

	c.senders.Add(1)
	c.mu.Unlock()
	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.stop:
		return errStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", fmt.Errorf("%w: %q", errNotFound, output)
	}

	value, open := <-channel
	if !open {
		return "undefined", nil
	}

	return value, nil
}
