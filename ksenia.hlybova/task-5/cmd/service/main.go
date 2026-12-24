package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/damnianx/task-5/pkg/conveyer"
	"github.com/damnianx/task-5/pkg/handlers"
)

const (
	conveyerBufferSize = 10
	runTimeout         = 2 * time.Second
	sendDelay          = 100 * time.Millisecond
)

func main() {
	conv := conveyer.New(conveyerBufferSize)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep1", "sep2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep1", "sep2"}, "out")

	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	go func() {
		err := conv.Run(ctx)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stdout, "Run finished with error: %v\n", err)
		}
	}()

	time.Sleep(sendDelay)

	_ = conv.Send("in", "hello")
	_ = conv.Send("in", "world")
	_, _ = fmt.Fprintf(os.Stdout, "Recv: %s\n", mustRecv(conv, "out"))
	_, _ = fmt.Fprintf(os.Stdout, "Recv: %s\n", mustRecv(conv, "out"))
}

func mustRecv(conv conveyer.Conveyor, channelName string) string {
	res, err := conv.Recv(channelName)
	if err != nil {
		return err.Error()
	}

	return res
}
