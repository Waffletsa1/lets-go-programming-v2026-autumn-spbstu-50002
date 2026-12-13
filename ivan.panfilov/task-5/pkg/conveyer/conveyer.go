package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	Undefined = "undefined"
)

var (
	ErrChanNotFound = errors.New("chan not found")
)

type Conveyer interface {
	RegisterDecorator(handler func(ctx context.Context, input chan string, output chan string) error, input string, output string)
	RegisterMultiplexer(handler func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string)
	RegisterSeparator(handler func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	size     int
	mu       sync.RWMutex
}

func New(size int) Conveyer {
	return &conveyer{
		channels: make(map[string]chan string),
		size:     int(size),
	}
}

func (c *conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *conveyer) get(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.channels[name]

	return ch, ok
}

func (c *conveyer) RegisterDecorator(handler func(ctx context.Context, input chan string, output chan string) error, input string, output string) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *conveyer) RegisterMultiplexer(handler func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	in := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		in = append(in, c.getOrCreate(name))
	}
	out := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *conveyer) RegisterSeparator(handler func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	in := c.getOrCreate(input)
	out := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		out = append(out, c.getOrCreate(name))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)

	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	channels := make([]chan string, 0, len(c.channels))
	for _, ch := range c.channels {
		channels = append(channels, ch)
	}
	c.mu.RUnlock()

	errCh := make(chan error, len(handlers))

	wg := sync.WaitGroup{}
	wg.Add(len(handlers))

	for _, handler := range handlers {
		go func() {
			defer wg.Done()

			errCh <- handler(runCtx)
		}()
	}

	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	var firstErr error
	received := 0
	select {
	case <-ctx.Done():
	case err := <-errCh:
		received++
		if err != nil {
			firstErr = err
		}
		cancel()
	case <-finished:
	}
	cancel()
	wg.Wait()

	for i := received; i < len(handlers); i++ {
		if err := <-errCh; err != nil && firstErr == nil {
			firstErr = err
		}
	}

	for _, ch := range channels {
		close(ch)
	}

	return firstErr
}

func (c *conveyer) Send(input string, data string) error {
	ch, ok := c.get(input)
	if !ok {
		return ErrChanNotFound
	}

	ch <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	ch, ok := c.get(output)
	if !ok {
		return "", ErrChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return Undefined, nil
	}

	return data, nil
}
