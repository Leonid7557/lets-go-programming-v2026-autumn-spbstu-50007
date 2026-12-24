package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	errAlreadyStarted = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
	errChanNotFound   = errors.New("chan not found")
)

type Conveyer struct {
	mu       sync.Mutex
	sendMu   sync.RWMutex
	started  bool
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	stopping chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		sendMu:   sync.RWMutex{},
		started:  false,
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) Send(input, data string) error {
	channel := c.findChannel(input)
	if channel == nil {
		return fmt.Errorf("%w: %q", errChanNotFound, input)
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return errStopped
	default:
	}

	select {
	case <-c.stopping:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel := c.findChannel(output)
	if channel == nil {
		return "", fmt.Errorf("%w: %q", errChanNotFound, output)
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}

func (c *Conveyer) findChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.channels[name]
}
