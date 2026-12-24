package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
)

const Undefined = "undefined"

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []handlerFunc
	stop     chan struct{}
	stopped  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]handlerFunc, 0),
		stop:     nil,
		stopped:  false,
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	channel, ok := c.channels[name]
	if ok {
		return channel
	}

	channel = make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreate(input)
	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := make([]chan string, len(inputs))
	for index, name := range inputs {
		inputChans[index] = c.getOrCreate(name)
	}

	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreate(input)

	outputChans := make([]chan string, len(outputs))
	for index, name := range outputs {
		outputChans[index] = c.getOrCreate(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Send(name string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.stopped {
		return ErrConveyerStopped
	}

	channel, ok := c.channels[name]
	if !ok {
		return ErrChanNotFound
	}

	select {
	case channel <- data:
		return nil
	case <-c.stop:
		return ErrConveyerStopped
	}
}

func (c *Conveyer) Recv(name string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[name]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	value, opened := <-channel
	if !opened {
		return Undefined, nil
	}

	return value, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.Lock()

	if c.stop == nil {
		c.stop = make(chan struct{})
	}

	handlers := c.handlers

	c.mu.Unlock()

	var waitGroup sync.WaitGroup

	errChan := make(chan error, len(handlers))

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handler handlerFunc) {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errChan <- err
			}
		}(handler)
	}

	allDone := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(allDone)
	}()

	runErr := waitFinish(ctx, errChan, allDone)

	cancel()
	<-allDone

	close(c.stop)

	c.mu.Lock()
	c.stopped = true

	for _, channel := range c.channels {
		close(channel)
	}

	c.mu.Unlock()

	return runErr
}

func waitFinish(ctx context.Context, errChan chan error, allDone chan struct{}) error {
	select {
	case <-ctx.Done():
		return nil
	case err := <-errChan:
		return err
	case <-allDone:
		return nil
	}
}
