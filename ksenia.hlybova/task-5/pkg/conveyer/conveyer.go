package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyor interface {
	RegisterDecorator(
		handler func(context.Context, chan string, chan string) error,
		input, output string,
	)
	RegisterMultiplexer(
		handler func(context.Context, []chan string, chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handler func(context.Context, chan string, []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	size     int
	channels map[string]chan string
	workers  []func(context.Context) error
	mutex    sync.RWMutex
}

func New(size int) *conveyer {
	return &conveyer{
		size:     size,
		channels: make(map[string]chan string),
		workers:  make([]func(context.Context) error, 0),
		mutex:    sync.RWMutex{},
	}
}

func (conv *conveyer) getChan(name string) chan string {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	if channel, exists := conv.channels[name]; exists {
		return channel
	}

	channel := make(chan string, conv.size)
	conv.channels[name] = channel

	return channel
}

func (conv *conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChan := conv.getChan(input)
	outputChan := conv.getChan(output)

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (conv *conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := conv.getChan(input)
	outputChans := make([]chan string, len(outputs))

	for index, name := range outputs {
		outputChans[index] = conv.getChan(name)
	}

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (conv *conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, len(inputs))

	for index, name := range inputs {
		inputChans[index] = conv.getChan(name)
	}

	outputChan := conv.getChan(output)

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (conv *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errorChan := make(chan error, len(conv.workers))

	waitGroup.Add(len(conv.workers))

	for _, worker := range conv.workers {
		go func(workerFunc func(context.Context) error) {
			defer waitGroup.Done()

			if err := workerFunc(runCtx); err != nil {
				select {
				case errorChan <- err:
				default:
				}
			}
		}(worker)
	}

	var resultErr error

	select {
	case <-runCtx.Done():
		resultErr = nil
	case err := <-errorChan:
		resultErr = err

		cancel()
	}

	waitGroup.Wait()

	conv.mutex.Lock()

	for _, channel := range conv.channels {
		close(channel)
	}

	conv.mutex.Unlock()

	return resultErr
}

func (conv *conveyer) Send(input string, data string) error {
	conv.mutex.RLock()
	channel, exists := conv.channels[input]
	conv.mutex.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (conv *conveyer) Recv(output string) (string, error) {
	conv.mutex.RLock()
	channel, exists := conv.channels[output]
	conv.mutex.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return val, nil
}
