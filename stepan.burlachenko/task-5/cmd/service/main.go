package main

import (
	"context"
	"log"
	"time"

	"github.com/stepches/task-4/pkg/conveyer"
	"github.com/stepches/task-4/pkg/handlers"
)

const runTimeout = 3 * time.Second

func main() {
	conv := conveyer.New(0)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	go func() {
		if err := conv.Send("in", "hello"); err != nil {
			log.Println("send:", err)
		}

		if err := conv.Send("in", "no decorator boom"); err != nil {
			log.Println("send:", err)
		}
	}()

	go func() {
		for {
			value, err := conv.Recv("out")
			if err != nil {
				log.Println("recv:", err)

				return
			}

			log.Println("recv:", value)

			if value == conveyer.Undefined {
				return
			}
		}
	}()

	log.Println("run finished:", conv.Run(ctx))
}
