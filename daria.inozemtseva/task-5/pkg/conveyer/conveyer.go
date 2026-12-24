package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer interface {
	RegisterDecorator(
		handlerFunc func(context.Context, chan string, chan string) error,
		input, output string,
	)
	RegisterMultiplexer(
		handlerFunc func(context.Context, []chan string, chan string) error,
		inputs []string, output string,
	)
	RegisterSeparator(
		handlerFunc func(context.Context, chan string, []chan string) error,
		input string, outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	size     int
	channels map[string]chan string
	workers  []func(context.Context) error
	mu       sync.RWMutex
}

func New(size int) *conveyer {
	return &conveyer{
		size:     size,
		channels: make(map[string]chan string),
		workers:  nil,
		mu:       sync.RWMutex{},
	}
}

func (c *conveyer) getChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *conveyer) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChannel := c.getChan(input)
	outputChannel := c.getChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
}

func (c *conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	inputChannel := c.getChan(input)
	outputChannels := make([]chan string, len(outputs))

	for index, name := range outputs {
		outputChannels[index] = c.getChan(name)
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
}

func (c *conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	inputChannels := make([]chan string, len(inputs))

	for index, name := range inputs {
		inputChannels[index] = c.getChan(name)
	}

	outputChannel := c.getChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannels, outputChannel)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(c.workers))
	waitGroup.Add(len(c.workers))

	for _, worker := range c.workers {
		go func(w func(context.Context) error) {
			defer waitGroup.Done()

			if err := w(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(worker)
	}

	done := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var runErr error

	select {
	case <-done:
		runErr = nil
	case <-runCtx.Done():
		runErr = nil

		<-done
	case err := <-errCh:
		runErr = err

		cancel()

		<-done
	}

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()

	if runErr != nil {
		return runErr
	}

	return nil
}

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	value, isOpen := <-channel

	if !isOpen {
		return Undefined, nil
	}

	return value, nil
}
