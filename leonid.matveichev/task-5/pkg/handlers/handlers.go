package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
)

var (
	errCannotDecorate = errors.New("string can't be decorated")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return errCannotDecorate
			}

			if !strings.HasPrefix(value, decoratorPrefix) {
				value = decoratorPrefix + value
			}

			forward(ctx, output, value)
		}
	}

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	index := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if len(outputs) > 0 {
				forward(ctx, outputs[index], value)
				index = (index + 1) % len(outputs)
			}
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
		case value, open := <-input:
			if !open {
				return
			}

			if !strings.Contains(value, "no multiplexer") {
				forward(ctx, output, value)
			}
		}
	}
}

func forward(ctx context.Context, output chan<- string, value string) {
	select {
	case <-ctx.Done():
	case output <- value:
	}
}
