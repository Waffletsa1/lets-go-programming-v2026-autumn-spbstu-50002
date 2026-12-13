package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Waffletsa1/task-5/pkg/conveyer"
	"github.com/Waffletsa1/task-5/pkg/handlers"
)

const (
	bufferSize  = 10
	numMessages = 6
)

func main() {
	var c conveyer.Conveyer = conveyer.New(bufferSize)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"odd", "even"})
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "odd", "oddDecorated")
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "even", "evenDecorated")
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"oddDecorated", "evenDecorated"}, "output")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pipelineDone := make(chan struct{})

	go func() {
		for i := 0; i < numMessages; i++ {
			if err := c.Send("input", fmt.Sprintf("data %d", i)); err != nil {
				fmt.Println("send error:", err)
			}
		}

		<-pipelineDone

		if err := c.Send("input", "no decorator here"); err != nil {
			fmt.Println("send error:", err)
		}
	}()

	go func() {
		defer close(pipelineDone)

		received := 0
		for received < numMessages {
			data, err := c.Recv("output")
			if err != nil {
				fmt.Println("recv error:", err)

				return
			}
			if data == conveyer.Undefined {
				return
			}

			fmt.Println(data)
			received++
		}
	}()

	fmt.Println("Run result:", c.Run(ctx))
}
