package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const decorationPrefix = "decorated: "

var errCantDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("%w: %q", errCantDecorate, data)
			}

			if !strings.HasPrefix(data, decorationPrefix) {
				data = decorationPrefix + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	count := len(outputs)
	if count == 0 {
		return nil
	}

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[idx] <- data:
				idx = (idx + 1) % count
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	forward := func(in chan string) {
		for {
			select {
			case <-ctx.Done():
				return
			case data, ok := <-in:
				if !ok {
					return
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				select {
				case output <- data:
				case <-ctx.Done():
					return
				}
			}
		}
	}

	if len(inputs) == 1 {
		forward(inputs[0])

		return nil
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, channel := range inputs {
		in := channel

		go func() {
			defer waitGroup.Done()
			forward(in)
		}()
	}

	waitGroup.Wait()

	return nil
}
