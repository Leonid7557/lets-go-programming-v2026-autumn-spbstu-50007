package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	Size     int
	Chans    map[string]chan string
	Mut      sync.RWMutex
	Handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		Size:     size,
		Chans:    make(map[string]chan string),
		Mut:      sync.RWMutex{},
		Handlers: nil,
	}
}

func (c *Conveyer) HaveChan(name string) chan string {
	channel, ok := c.Chans[name]
	if ok {
		return channel
	}

	channel = make(chan string, c.Size)
	c.Chans[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.Mut.Lock()
	defer c.Mut.Unlock()

	inCh := c.HaveChan(input)
	outCh := c.HaveChan(output)

	c.Handlers = append(c.Handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.Mut.Lock()
	defer c.Mut.Unlock()

	inCh := c.HaveChan(input)
	outChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outChans = append(outChans, c.HaveChan(name))
	}

	c.Handlers = append(c.Handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outChans)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.Mut.Lock()
	defer c.Mut.Unlock()

	inChans := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inChans = append(inChans, c.HaveChan(name))
	}

	outCh := c.HaveChan(output)

	c.Handlers = append(c.Handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inChans, outCh)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.Mut.RLock()
	channel, ok := c.Chans[input]
	c.Mut.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.Mut.RLock()
	channel, ok := c.Chans[output]
	c.Mut.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	val, isOpen := <-channel
	if !isOpen {
		return Undefined, nil
	}

	return val, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wGroup sync.WaitGroup

	errCh := make(chan error, len(c.Handlers))

	for _, handler := range c.Handlers {
		wGroup.Add(1)

		go func(handle func(context.Context) error) {
			defer wGroup.Done()

			if err := handle(runCtx); err != nil {
				errCh <- err

				cancel()
			}
		}(handler)
	}

	wGroup.Wait()
	c.closeChans()

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) closeChans() {
	c.Mut.Lock()
	defer c.Mut.Unlock()

	for _, channel := range c.Chans {
		close(channel)
	}
}
