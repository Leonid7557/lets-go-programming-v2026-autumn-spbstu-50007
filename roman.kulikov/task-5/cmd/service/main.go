package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/MrMAROdev/task-5/pkg/conveyer"
	"github.com/MrMAROdev/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipeline := conveyer.New(0)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	done := make(chan error, 1)

	go func() { done <- pipeline.Run(ctx) }()

	err := copyLines(pipeline)

	cancel()

	if runErr := <-done; runErr != nil {
		return fmt.Errorf("run conveyer: %w", runErr)
	}

	return err
}

func copyLines(pipeline *conveyer.Conveyer) error {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if err := pipeline.Send("input", scanner.Text()); err != nil {
			return fmt.Errorf("send line: %w", err)
		}

		line, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("receive line: %w", err)
		}

		if line == "undefined" {
			break
		}

		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return fmt.Errorf("write line: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read line: %w", err)
	}

	return nil
}
