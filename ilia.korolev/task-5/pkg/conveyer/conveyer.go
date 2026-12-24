package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrAlreadyRunning = errors.New("conveyer is already running")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	running   bool
	closed    bool
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	var conv Conveyer
	conv.size = size
	conv.channels = make(map[string]chan string)

	return &conv
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	inChs := make([]chan string, len(inputs))

	for i, name := range inputs {
		inChs[i] = c.getOrCreateChan(name)
	}

	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	inCh := c.getOrCreateChan(input)
	outChs := make([]chan string, len(outputs))

	for i, name := range outputs {
		outChs[i] = c.getOrCreateChan(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outChs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.running {
		c.mu.Unlock()

		return ErrAlreadyRunning
	}

	c.running = true
	handlers := make([]func(context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, 1)

	for _, h := range handlers {
		handler := h

		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			err := handler(runCtx)
			if err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}()
	}

	waitGroup.Wait()
	c.closeChannels()

	select {
	case err := <-errCh:
		return fmt.Errorf("conveyer run failed: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) closeChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		c.closed = true

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, ok := c.channels[input]
	closed := c.closed
	c.mu.RUnlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	if closed {
		return ErrConveyerClosed
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
