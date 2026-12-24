package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const prefix = "decorated: "

var (
	errCannotDecorate  = errors.New("can't be decorated")
	errNoSeparatorOuts = errors.New("separator requires at least one output")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("%q %w", data, errCannotDecorate)
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			forward(ctx, output, data)
		}
	}

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoSeparatorOuts
	}

	next := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			forward(ctx, outputs[next], data)

			next = (next + 1) % len(outputs)
		}
	}

	return nil
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}

		workers.Add(1)

		go func() {
			defer workers.Done()

			mergeInput(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func mergeInput(ctx context.Context, input <-chan string, output chan<- string) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case data, open := <-input:
			if !open {
				return
			}

			if !strings.Contains(data, "no multiplexer") {
				forward(ctx, output, data)
			}
		}
	}
}

func forward(ctx context.Context, output chan<- string, data string) {
	select {
	case <-ctx.Done():
	case output <- data:
	}
}
