package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errAlreadyRunning  = errors.New("conveyer is already running")
	errConveyerStopped = errors.New("conveyer is stopped")
	errUnknownChannel  = errors.New("chan not found")
)

type stageFunc func(context.Context) error

type Conveyer struct {
	mu         sync.RWMutex
	bufferSize int
	channels   map[string]chan string
	stages     []stageFunc
	running    bool
	stopped    bool
	done       chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:         sync.RWMutex{},
		bufferSize: size,
		channels:   make(map[string]chan string),
		stages:     nil,
		running:    false,
		stopped:    false,
		done:       make(chan struct{}),
	}
}

func (c *Conveyer) resolve(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.bufferSize)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) resolveAll(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, c.resolve(name))
	}

	return channels
}

func (c *Conveyer) lookup(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[name]

	return channel, exists
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	inputChannel := c.resolve(input)
	outputChannel := c.resolve(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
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

	if c.running {
		return
	}

	inputChannels := c.resolveAll(inputs)
	outputChannel := c.resolve(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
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

	if c.running {
		return
	}

	inputChannel := c.resolve(input)
	outputChannels := c.resolveAll(outputs)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.running {
		c.mu.Unlock()

		return errAlreadyRunning
	}

	c.running = true

	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	failures := make(chan error, len(c.stages))

	for _, current := range c.stages {
		workers.Add(1)

		go func(stage stageFunc) {
			defer workers.Done()

			if err := stage(runCtx); err != nil {
				failures <- err

				cancel()
			}
		}(current)
	}

	workers.Wait()

	close(c.done)

	c.mu.Lock()

	c.stopped = true

	for _, channel := range c.channels {
		close(channel)
	}

	c.mu.Unlock()

	select {
	case err := <-failures:
		return fmt.Errorf("conveyer stage: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w: %q", errUnknownChannel, input)
	}

	if c.stopped {
		return errConveyerStopped
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.lookup(output)
	if !exists {
		return "", fmt.Errorf("%w: %q", errUnknownChannel, output)
	}

	value, open := <-channel
	if !open {
		return "undefined", nil
	}

	return value, nil
}
