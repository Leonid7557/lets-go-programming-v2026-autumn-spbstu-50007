package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
	}
}

func (conv *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreate(input)
	outputChan := conv.getOrCreate(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChans := conv.getOrCreateAll(inputs)
	outputChan := conv.getOrCreate(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (conv *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreate(input)
	outputChans := conv.getOrCreateAll(outputs)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (conv *Conveyer) Run(ctx context.Context) error {
	defer conv.closeAll()

	group, groupCtx := errgroup.WithContext(ctx)

	conv.mutex.RLock()

	for _, handler := range conv.handlers {
		group.Go(func() error {
			return handler(groupCtx)
		})
	}

	conv.mutex.RUnlock()

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (conv *Conveyer) Send(input string, data string) error {
	channel, err := conv.get(input)
	if err != nil {
		return err
	}

	channel <- data

	return nil
}

func (conv *Conveyer) Recv(output string) (string, error) {
	channel, err := conv.get(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}

func (conv *Conveyer) get(name string) (chan string, error) {
	conv.mutex.RLock()
	defer conv.mutex.RUnlock()

	channel, ok := conv.channels[name]
	if !ok {
		return nil, ErrChanNotFound
	}

	return channel, nil
}

func (conv *Conveyer) getOrCreate(name string) chan string {
	channel, ok := conv.channels[name]
	if !ok {
		channel = make(chan string, conv.size)
		conv.channels[name] = channel
	}

	return channel
}

func (conv *Conveyer) getOrCreateAll(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, conv.getOrCreate(name))
	}

	return channels
}

func (conv *Conveyer) closeAll() {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	for _, channel := range conv.channels {
		close(channel)
	}
}
