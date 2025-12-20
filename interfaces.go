package lockstep

import (
	"context"
	"log"
	"time"
)

type Input interface {
	Name() string
	Start(ctx context.Context, inputs InputStore, log *log.Logger)
}

type Output interface {
	Name() string
	Optional() bool
	Commit(ctx context.Context, outputs OutputStore) error
}

type Op func(
	inputs InputSnapshot,
	state StateStore,
	outputs OutputStore,
	dt time.Duration,
)

type InputStore interface {
	ValueWriter
	Snapshot() InputSnapshot
}

type StateStore interface {
	ValueReader
	ValueWriter
	Namespace(name string) StateStore
}

type OutputStore interface {
	ValueReader
	ValueWriter
}

type InputSnapshot interface {
	ValueReader
}

type ValueReader interface {
	Get(name string) (any, bool)
}

type ValueWriter interface {
	Set(name string, v any)
}
