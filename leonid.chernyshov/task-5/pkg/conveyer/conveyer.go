package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const emptyValue = "undefined"

var (
	errAlreadyRunning = errors.New("conveyer already running")
	errStopped        = errors.New("conveyer stopped")
	errChannelMissing = errors.New("chan not found")
)

type Conveyer struct {
	mu       sync.Mutex
	sendMu   sync.RWMutex
	running  bool
	bufSize  int
	channels map[string]chan string
	workers  []func(context.Context) error
	stopCh   chan struct{}
}

func New(bufSize int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		sendMu:   sync.RWMutex{},
		running:  false,
		bufSize:  bufSize,
		channels: make(map[string]chan string),
		workers:  nil,
		stopCh:   make(chan struct{}),
	}
}

func (c *Conveyer) Send(name, data string) error {
	channel := c.lookup(name)
	if channel == nil {
		return fmt.Errorf("%w: %q", errChannelMissing, name)
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopCh:
		return errStopped
	default:
	}

	select {
	case <-c.stopCh:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(name string) (string, error) {
	channel := c.lookup(name)
	if channel == nil {
		return "", fmt.Errorf("%w: %q", errChannelMissing, name)
	}

	data, ok := <-channel
	if !ok {
		return emptyValue, nil
	}

	return data, nil
}

func (c *Conveyer) lookup(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.channels[name]
}
