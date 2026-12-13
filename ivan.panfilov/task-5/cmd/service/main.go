package main

import (
	"context"
	"log"
	"time"

	"github.com/Waffletsa1/task-5/pkg/conveyer"
	"github.com/Waffletsa1/task-5/pkg/handlers"
)

const (
	bufferSize  = 10
	numMessages = 6
	timeout     = 5 * time.Second
)

func main() {
	c := conveyer.New(bufferSize)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"odd", "even"})
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "odd", "oddDecorated")
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "even", "evenDecorated")
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"oddDecorated", "evenDecorated"}, "output")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	pipelineDone := make(chan struct{})

	go func() {
		for i := range numMessages {
			if err := c.Send("input", "data "+string(rune(i))); err != nil {
				log.Printf("data %d", i)
				log.Printf("send error: %v", err)
			}
		}

		<-pipelineDone

		if err := c.Send("input", "no decorator here"); err != nil {
			log.Printf("send error: %v", err)
		}
	}()

	go func() {
		defer close(pipelineDone)

		received := 0
		for received < numMessages {
			data, err := c.Recv("output")
			if err != nil {
				log.Printf("recv error: %v", err)

				return
			}

			if data == conveyer.Undefined {
				return
			}

			log.Print(data)

			received++
		}
	}()

	log.Printf("Run result: %v", c.Run(ctx))
}
