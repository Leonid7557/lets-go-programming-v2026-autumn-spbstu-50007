package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const emptyOutput = "undefined"

var (
	errUnknownChannel = errors.New("chan not found")
	errShuttingDown   = errors.New("pipeline is stopping")
	errAlreadyStarted = errors.New("pipeline can only be started once")
)

type Conveyer struct {
	mu       sync.Mutex
	sendMu   sync.RWMutex
	started  bool
	capacity int
	channels map[string]chan string
	stages   []func(context.Context) error
	stopping chan struct{}
}

func New(size int) *Conveyer {
	var pipeline Conveyer

	pipeline.capacity = size
	pipeline.channels = make(map[string]chan string)
	pipeline.stopping = make(chan struct{})

	return &pipeline
}

func (c *Conveyer) RegisterDecorator(
	decorate func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	source := c.connect(input)
	destination := c.connect(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return decorate(ctx, source, destination)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	merge func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	sources := c.connectAll(inputs)
	destination := c.connect(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return merge(ctx, sources, destination)
	})
}

func (c *Conveyer) RegisterSeparator(
	distribute func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	source := c.connect(input)
	destinations := c.connectAll(outputs)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return distribute(ctx, source, destinations)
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

	group, runCtx := errgroup.WithContext(ctx)
	for _, stage := range c.stages {
		group.Go(func() error {
			return stage(runCtx)
		})
	}

	<-runCtx.Done()
	close(c.stopping)

	err := group.Wait()

	c.sendMu.Lock()
	for _, link := range c.channels {
		close(link)
	}
	c.sendMu.Unlock()

	if err != nil {
		return fmt.Errorf("processing the pipeline: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(input, data string) error {
	link, err := c.lookup(input)
	if err != nil {
		return err
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return errShuttingDown
	default:
	}

	select {
	case <-c.stopping:
		return errShuttingDown
	case link <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	link, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	line, open := <-link
	if !open {
		return emptyOutput, nil
	}

	return line, nil
}

func (c *Conveyer) connect(name string) chan string {
	link, exists := c.channels[name]
	if !exists {
		link = make(chan string, c.capacity)
		c.channels[name] = link
	}

	return link
}

func (c *Conveyer) connectAll(names []string) []chan string {
	links := make([]chan string, len(names))
	for index, name := range names {
		links[index] = c.connect(name)
	}

	return links
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mu.Lock()
	link, exists := c.channels[name]
	c.mu.Unlock()

	if !exists {
		return nil, fmt.Errorf("%w: %q", errUnknownChannel, name)
	}

	return link, nil
}
