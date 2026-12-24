package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	prefix        = "decorated: "
	noDecorator   = "no decorator"
	noMultiplexer = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecorator) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			send(ctx, output, data)
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	for index := 0; ; index++ {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			send(ctx, outputs[index%len(outputs)], data)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	group := sync.WaitGroup{}

	for _, input := range inputs {
		group.Add(1)

		go func() {
			defer group.Done()

			forward(ctx, input, output)
		}()
	}

	group.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if !strings.Contains(data, noMultiplexer) {
				send(ctx, output, data)
			}
		}
	}
}

func send(ctx context.Context, output chan string, data string) {
	select {
	case <-ctx.Done():
	case output <- data:
	}
}
