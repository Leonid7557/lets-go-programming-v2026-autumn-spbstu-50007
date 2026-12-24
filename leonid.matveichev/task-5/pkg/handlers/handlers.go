package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const decoratorPrefix = "decorated: "

var errCannotDecorate = errors.New("string can't be decorated")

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

			if strings.HasPrefix(value, decoratorPrefix) {
				select {
				case <-ctx.Done():
					return nil
				case output <- value:
				}
			} else {
				select {
				case <-ctx.Done():
					return nil
				case output <- decoratorPrefix + value:
				}
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	currentIndex := 0
	outputCount := len(outputs)

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[currentIndex] <- value:
				currentIndex++
				if currentIndex >= outputCount {
					currentIndex = 0
				}
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, channel := range inputs {
		if channel == nil {
			continue
		}

		waitGroup.Add(1)

		go func(inputChannel <-chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case value, open := <-inputChannel:
					if !open {
						return
					}

					if strings.Contains(value, "no multiplexer") {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- value:
					}
				}
			}
		}(channel)
	}

	waitGroup.Wait()

	return nil
}
