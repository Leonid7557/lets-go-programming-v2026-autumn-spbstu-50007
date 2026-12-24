package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errAlreadyStarted  = errors.New("conveyer has already been started")
	errConveyerStopped = errors.New("conveyer is stopped")
	errChannelNotFound = errors.New("channel not found")
)

type Conveyer struct {
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	stopped  chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		channels: make(map[string]chan string),
		stopped:  make(chan struct{}),
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if ch, exists := c.channels[name]; exists {
		return ch
	}

	ch := make(chan string, 10)
	c.channels[name] = ch
	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inCh := c.getChannel(input)
	outCh := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannels := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChannels[i] = c.getChannel(name)
	}

	outputCh := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannels, outputCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inCh := c.getChannel(input)
	outputChannels := make([]chan string, len(outputs))
	for i, name := range outputs {
		outputChannels[i] = c.getChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	var wg sync.WaitGroup
	errCh := make(chan error, 1)

	for _, handler := range c.handlers {
		wg.Add(1)
		go func(fn func(context.Context) error) {
			defer wg.Done()
			if err := fn(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(handler)
	}

	wg.Wait()

	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	close(c.stopped)
	c.mu.Unlock()

	select {
	case err := <-errCh:
		return fmt.Errorf("handler failed: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", errChannelNotFound, input)
	}

	select {
	case ch <- data:
		return nil
	case <-c.stopped:
		return errConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChannelNotFound, output)
	}

	value, ok := <-ch
	if !ok {
		return "undefined", nil
	}

	return value, nil
}
