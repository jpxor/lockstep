package lockstep

import "context"

// CommitFunc
type CommitFunc[T any] func(ctx context.Context, val T) error

type SimpleOutput[T any] struct {
	name     string
	commit   CommitFunc[T]
	optional bool
}

func NewOutput[T any](
	name string,
	commit CommitFunc[T],
) *SimpleOutput[T] {
	return &SimpleOutput[T]{
		name:   name,
		commit: commit,
	}
}

func (o *SimpleOutput[T]) MakeOptional() *SimpleOutput[T] {
	o.optional = true
	return o
}

func (o *SimpleOutput[T]) Optional() bool {
	return o.optional
}

func (o *SimpleOutput[T]) Name() string {
	return o.name
}

func (o *SimpleOutput[T]) Commit(ctx context.Context, outputs OutputStore) error {
	v, ok := outputs.Get(o.name)
	if !ok {
		return nil
	}
	typedVal, ok := v.(T)
	if !ok {
		return nil
	}
	return o.commit(ctx, typedVal)
}
