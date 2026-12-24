package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

const decoratedPrefix = "decorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	counter := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			outputChan := outputs[counter%len(outputs)]
			counter++

			select {
			case <-ctx.Done():
				return nil
			case outputChan <- value:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	merged := make(chan string)

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go forwardInput(ctx, inputChan, merged, &waitGroup)
	}

	go func() {
		waitGroup.Wait()
		close(merged)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-merged:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}
}

func forwardInput(ctx context.Context, input chan string, merged chan string, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-input:
			if !ok {
				return
			}

			select {
			case <-ctx.Done():
				return
			case merged <- value:
			}
		}
	}
}
