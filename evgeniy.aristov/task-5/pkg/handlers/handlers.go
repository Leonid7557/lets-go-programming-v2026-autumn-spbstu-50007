package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const decorationPrefix = "decorated: "

var (
	errRejectedLine = errors.New("line can't be decorated")
	errNoBranches   = errors.New("separator needs an output channel")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		line, received := nextLine(ctx, input)
		if !received {
			return nil
		}

		if strings.Contains(line, "no decorator") {
			return fmt.Errorf("%w: %q", errRejectedLine, line)
		}

		if !strings.HasPrefix(line, decorationPrefix) {
			line = decorationPrefix + line
		}

		if !deliverLine(ctx, output, line) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoBranches
	}

	lane := 0

	for {
		line, received := nextLine(ctx, input)
		if !received || !deliverLine(ctx, outputs[lane], line) {
			return nil
		}

		lane = (lane + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var relays sync.WaitGroup

	relays.Add(len(inputs))

	for _, source := range inputs {
		go func() {
			defer relays.Done()

			relayLines(ctx, source, output)
		}()
	}

	relays.Wait()

	return nil
}

func relayLines(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		line, received := nextLine(ctx, input)
		if !received {
			return
		}

		if strings.Contains(line, "no multiplexer") {
			continue
		}

		if !deliverLine(ctx, output, line) {
			return
		}
	}
}

func nextLine(ctx context.Context, input <-chan string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}

	select {
	case <-ctx.Done():
		return "", false
	case line, open := <-input:
		return line, open
	}
}

func deliverLine(ctx context.Context, output chan<- string, line string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- line:
		return true
	}
}
