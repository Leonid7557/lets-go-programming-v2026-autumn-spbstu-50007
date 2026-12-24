package main

import (
	"context"

	"leonid.chernyshov/task-5/pkg/conveyer"
	"leonid.chernyshov/task-5/pkg/handlers"
)

const bufferSize = 3

func main() {
	pipe := conveyer.New(bufferSize)

	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipe.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep-1", "sep-2"})
	pipe.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep-1", "sep-2"}, "output")

	go func() {
		_ = pipe.Send("input", "hello world")
		_ = pipe.Send("input", "goodbye all")
	}()

	_ = pipe.Run(context.Background())
}
