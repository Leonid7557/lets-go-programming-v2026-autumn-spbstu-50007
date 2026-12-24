package main

import (
	"context"
	"os"
	"time"

	"github.com/dashyridze/task-5/pkg/conveyer"
	"github.com/dashyridze/task-5/pkg/handlers"
)

const (
	defaultBufferSize = 10
	timeoutSeconds    = 2
	sleepMillis       = 100
)

func main() {
	conv := conveyer.New(defaultBufferSize)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep1", "sep2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep1", "sep2"}, "out")

	ctx, cancel := context.WithTimeout(context.Background(), timeoutSeconds*time.Second)
	defer cancel()

	go func() {
		err := conv.Run(ctx)
		if err != nil {
			_, _ = os.Stdout.WriteString("Run finished with error: " + err.Error() + "\n")
		}
	}()

	time.Sleep(sleepMillis * time.Millisecond)

	_ = conv.Send("in", "hello")
	_ = conv.Send("in", "world")

	res1, err1 := conv.Recv("out")
	if err1 == nil {
		_, _ = os.Stdout.WriteString("Recv: " + res1 + "\n")
	}

	res2, err2 := conv.Recv("out")
	if err2 == nil {
		_, _ = os.Stdout.WriteString("Recv: " + res2 + "\n")
	}
}
