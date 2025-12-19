package lockstep

import (
	"context"
	"log"
)

type EventFunc[T any] func(ctx context.Context) (T, error)

type EventInput[T any] struct {
	name       string
	wait       EventFunc[T]
	initVal    T
	hasDefault bool
}

func NewEventInput[T any](
	name string,
	wait EventFunc[T],
) *EventInput[T] {
	return &EventInput[T]{
		name: name,
		wait: wait,
	}
}

func (e *EventInput[T]) SetDefault(val T) *EventInput[T] {
	e.initVal = val
	e.hasDefault = true
	return e
}

func (e *EventInput[T]) Name() string {
	return e.name
}

func (e *EventInput[T]) Start(
	ctx context.Context,
	inputs InputStore,
	log *log.Logger,
) {
	if e.hasDefault {
		inputs.Set(e.name, e.initVal)
	}
	go func() {
		for {
			val, err := e.wait(ctx)
			if err != nil {
				// Context cancellation or input shutdown
				log.Printf("EventInput '%q' wait error: %v", e.name, err)
				return
			}
			inputs.Set(e.name, val)
		}
	}()
}
