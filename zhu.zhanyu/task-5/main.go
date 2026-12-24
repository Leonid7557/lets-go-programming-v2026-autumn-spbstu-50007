package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zhuzhanyu-der/task-5/pkg/conveyer"
	"github.com/zhuzhanyu-der/task-5/pkg/handlers"
)

const (
	channelCapacity = 8
	settleTime      = 200 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	line := conveyer.New(channelCapacity)

	line.RegisterDecorator(handlers.PrefixDecoratorFunc, "source", "styled")
	line.RegisterSeparator(handlers.SeparatorFunc, "styled", []string{"branch-a", "branch-b"})
	line.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"branch-a", "branch-b"}, "merged")

	finished := make(chan error, 1)
	go func() {
		finished <- line.Run(ctx)
	}()

	for _, text := range []string{"hello", "no multiplexer demo", "world", "tail"} {
		if err := line.Send("source", text); err != nil {
			cancel()

			return fmt.Errorf("send: %w", err)
		}
	}

	time.Sleep(settleTime)
	cancel()

	for {
		message, err := line.Recv("merged")
		if err != nil {
			return fmt.Errorf("recv: %w", err)
		}

		if message == "undefined" {
			break
		}

		log.Println(message)
	}

	if err := <-finished; err != nil {
		return fmt.Errorf("conveyer: %w", err)
	}

	return nil
}
