package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Leonid7557/task-5/pkg/conveyer"
	"github.com/Leonid7557/task-5/pkg/handlers"
)

const (
	bufferSize    = 10
	sleepDuration = 200 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := conveyer.New(bufferSize)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"out1", "out2"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "final")

	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()

	messages := []string{
		"Hello world!",
		"Privet vsem",
		"no multiplexer test",
		"Konec",
	}

	for _, msg := range messages {
		if err := c.Send("input", msg); err != nil {
			cancel()
			return fmt.Errorf("send: %w", err)
		}
	}

	time.Sleep(sleepDuration)

	cancel()

	for {
		v, err := c.Recv("final")
		if err != nil {
			return fmt.Errorf("recv: %w", err)
		}
		if v == "undefined" {
			break
		}
		fmt.Println(v)
	}

	if err := <-done; err != nil {
		return fmt.Errorf("conveyer: %w", err)
	}

	return nil
}
