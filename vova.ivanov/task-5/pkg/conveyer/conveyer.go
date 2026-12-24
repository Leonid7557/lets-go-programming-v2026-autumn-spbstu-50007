package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errStarted      = errors.New("conveyer already started")
)

type Conveyer struct {
	mu       sync.Mutex
	sends    sync.WaitGroup
	size     int
	channels map[string]chan string
	jobs     []func(context.Context) error
	started  bool
	stop     chan struct{}
}

func New(size int) *Conveyer {
	var result Conveyer

	result.size = size
	result.channels = make(map[string]chan string)
	result.stop = make(chan struct{})

	return &result
}

func (c *Conveyer) channel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, c.channel(name))
	}

	return channels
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

	in := c.channel(input)
	out := c.channel(output)
	c.jobs = append(c.jobs, func(ctx context.Context) error {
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

	in := c.channelList(inputs)
	out := c.channel(output)
	c.jobs = append(c.jobs, func(ctx context.Context) error {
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

	in := c.channel(input)
	out := c.channelList(outputs)
	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errStarted
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	failures := make(chan error, 1)

	workers.Add(len(c.jobs))

	for _, job := range c.jobs {
		go func() {
			defer workers.Done()

			if err := job(ctx); err != nil {
				select {
				case failures <- err:
				default:
				}

				cancel()
			}
		}()
	}

	<-ctx.Done()

	c.mu.Lock()
	close(c.stop)
	c.mu.Unlock()

	workers.Wait()
	c.sends.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) beginSend(name string) (chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[name]
	if !exists {
		return nil, errChanNotFound
	}

	select {
	case <-c.stop:
		return nil, errStopped
	default:
		c.sends.Add(1)
	}

	return channel, nil
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.beginSend(input)
	if err != nil {
		return err
	}

	defer c.sends.Done()

	select {
	case <-c.stop:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", errChanNotFound
	}

	value, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return value, nil
}
