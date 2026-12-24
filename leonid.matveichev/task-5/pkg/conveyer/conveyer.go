package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const defaultBufferSize = 10

var (
	errAlreadyStarted  = errors.New("conveyer has already been started")
	errConveyerStopped = errors.New("conveyer is stopped")
	errChannelNotFound = errors.New("chan not found")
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
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		stopped:  make(chan struct{}),
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, defaultBufferSize)
	c.channels[name] = channel

	return channel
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

	inputChannel := c.getChannel(input)
	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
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

	inputChannels := make([]chan string, len(inputs))
	for index, name := range inputs {
		inputChannels[index] = c.getChannel(name)
	}

	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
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

	inputChannel := c.getChannel(input)

	outputChannels := make([]chan string, len(outputs))
	for index, name := range outputs {
		outputChannels[index] = c.getChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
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

	var waitGroup sync.WaitGroup

	errorChannel := make(chan error, 1)

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handlerFunc func(context.Context) error) {
			defer waitGroup.Done()

			if err := handlerFunc(ctx); err != nil {
				select {
				case errorChannel <- err:
				default:
				}
			}
		}(handler)
	}

	waitGroup.Wait()

	c.mu.Lock()

	for _, channel := range c.channels {
		close(channel)
	}

	close(c.stopped)

	c.mu.Unlock()

	select {
	case err := <-errorChannel:
		return fmt.Errorf("handler failed: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", errChannelNotFound, input)
	}

	select {
	case channel <- data:
		return nil
	case <-c.stopped:
		return errConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChannelNotFound, output)
	}

	value, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return value, nil
}
