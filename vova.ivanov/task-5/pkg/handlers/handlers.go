package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const prefix = "decorated: "

var (
	errDecorator = errors.New("can't be decorated")
	errNoOutputs = errors.New("no output channels")
)

func send(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return errDecorator
			}

			if !strings.HasPrefix(value, prefix) {
				value = prefix + value
			}

			if !send(ctx, output, value) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[index], value) {
				return nil
			}

			index = (index + 1) % len(outputs)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer workers.Done()
			forward(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(value, "no multiplexer") {
				continue
			}

			if !send(ctx, output, value) {
				return
			}
		}
	}
}
