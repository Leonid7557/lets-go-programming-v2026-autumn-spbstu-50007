package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const DecoratorPrefix = "decorated: "

var errCannotDecorate = errors.New("data can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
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

			if !strings.HasPrefix(value, DecoratorPrefix) {
				value = DecoratorPrefix + value
			}

			if !emit(ctx, output, value) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		<-ctx.Done()

		return nil
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if !emit(ctx, outputs[next], value) {
				return nil
			}

			next++
			if next == len(outputs) {
				next = 0
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}

		readers.Add(1)

		go func(source chan string) {
			defer readers.Done()
			merge(ctx, source, output)
		}(input)
	}

	readers.Wait()

	return nil
}

func merge(ctx context.Context, source chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, open := <-source:
			if !open {
				return
			}

			if strings.Contains(value, "no multiplexer") {
				continue
			}

			if !emit(ctx, output, value) {
				return
			}
		}
	}
}

func emit(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}
