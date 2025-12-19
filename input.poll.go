package lockstep

import (
	"context"
	"log"
	"time"
)

// PollFunc is user-supplied polling logic.
// It should return quickly and NOT block for long durations.
type PollFunc[T any] func(ctx context.Context) (T, error)

type PollInput[T any] struct {
	name       string
	interval   time.Duration
	poll       PollFunc[T]
	initVal    T
	hasDefault bool
}

func NewPollInput[T any](
	name string,
	interval time.Duration,
	poll PollFunc[T],
) *PollInput[T] {
	return &PollInput[T]{
		name:     name,
		interval: interval,
		poll:     poll,
	}
}

func (p *PollInput[T]) SetDefault(val T) *PollInput[T] {
	p.initVal = val
	p.hasDefault = true
	return p
}

func (p *PollInput[T]) Name() string {
	return p.name
}

func (p *PollInput[T]) Start(
	ctx context.Context,
	inputs InputStore,
	log *log.Logger,
) {
	if p.hasDefault {
		inputs.Set(p.name, p.initVal)
	}

	pollOnce := func() {
		val, err := p.poll(ctx)
		if err != nil {
			log.Printf("PollInput '%q' poll error: %v", p.name, err)
			return
		}
		inputs.Set(p.name, val)
	}

	// first poll before allowing engine to proceed
	pollOnce()

	go func() {
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				pollOnce()
			}
		}
	}()
}
