package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const decoratedPrefix = "decorated: "

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("separator requires at least one output")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("%q %w", data, errCannotDecorate)
			}

			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}

			if err := forward(ctx, output, data); err != nil {
				return err
			}
		}
	}

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if err := forward(ctx, outputs[next], data); err != nil {
				return err
			}

			next = (next + 1) % len(outputs)
		}
	}

	return nil
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var group sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}

		group.Add(1)

		go func(channel chan string) {
			defer group.Done()

			_ = merge(ctx, channel, output)
		}(input)
	}

	group.Wait()

	return nil
}

func merge(ctx context.Context, input <-chan string, output chan<- string) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if !strings.Contains(data, "no multiplexer") {
				if err := forward(ctx, output, data); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func forward(ctx context.Context, output chan<- string, data string) error {
	select {
	case <-ctx.Done():
		return nil
	case output <- data:
		return nil
	}
}
