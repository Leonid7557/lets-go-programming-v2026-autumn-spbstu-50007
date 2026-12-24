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
	sleepDuration = 500 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}

	log.Println("Conveyer completed successfully")
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipeline := conveyer.New(bufferSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"branch1", "branch2"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"branch1", "branch2"}, "output")

	resultChannel := make(chan error, 1)
	go func() {
		resultChannel <- pipeline.Run(ctx)
	}()

	messages := []string{
		"Hello",
		"World",
		"no multiplexer test",
		"Final message",
	}

	for _, msg := range messages {
		if err := pipeline.Send("input", msg); err != nil {
			cancel()

			return fmt.Errorf("failed to send message: %w", err)
		}
	}

	time.Sleep(sleepDuration)
	cancel()

	for {
		value, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("failed to receive: %w", err)
		}

		if value == "undefined" {
			break
		}

		log.Printf("Received: %s", value)
	}

	if err := <-resultChannel; err != nil {
		return fmt.Errorf("pipeline error: %w", err)
	}

	return nil
}
