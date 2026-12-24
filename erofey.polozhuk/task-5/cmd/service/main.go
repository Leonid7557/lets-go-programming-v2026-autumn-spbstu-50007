package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/pouya350/task-5/pkg/conveyer"
	"github.com/pouya350/task-5/pkg/handlers"
)

const (
	bufferSize  = 10
	workTimeout = 2 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	conv := conveyer.New(bufferSize)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "factory_in", "marked")
	conv.RegisterSeparator(handlers.SeparatorFunc, "marked", []string{"worker_1", "worker_2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"worker_1", "worker_2"}, "factory_out")

	ctx, cancel := context.WithTimeout(context.Background(), workTimeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- conv.Run(ctx)
	}()

	items := []string{
		"worker 1: detail A",
		"worker 2: detail B",
		"worker 3: defect no multiplexer",
		"decorated: worker 4: detail C",
	}

	for _, item := range items {
		if err := conv.Send("factory_in", item); err != nil {
			return fmt.Errorf("send: %w", err)
		}
	}

	for {
		val, err := conv.Recv("factory_out")
		if err != nil {
			return fmt.Errorf("recv: %w", err)
		}

		if val == conveyer.Undefined {
			log.Println("shift ended")

			break
		}

		log.Println("ready:", val)
	}

	if err := <-done; err != nil {
		return fmt.Errorf("conveyer: %w", err)
	}

	log.Println("factory stopped")

	return nil
}
