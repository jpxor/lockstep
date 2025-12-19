package get

import (
	"fmt"

	"github.com/jpxor/lockstep"
)

func Float64(store lockstep.ValueReader, name string) float64 {
	v, ok := store.Get(name)
	if !ok {
		panic(fmt.Sprintf("input %q not found", name))
	}
	val, ok := v.(float64)
	if !ok {
		panic(fmt.Sprintf("input %q has wrong type: expected float64, got %T", name, v))
	}
	return val
}

func Int32(store lockstep.ValueReader, name string) int32 {
	v, ok := store.Get(name)
	if !ok {
		panic(fmt.Sprintf("input %q not found", name))
	}
	val, ok := v.(int32)
	if !ok {
		panic(fmt.Sprintf("input %q has wrong type: expected int32, got %T", name, v))
	}
	return val
}

func Bool(store lockstep.ValueReader, name string) bool {
	v, ok := store.Get(name)
	if !ok {
		panic(fmt.Sprintf("input %q not found", name))
	}
	val, ok := v.(bool)
	if !ok {
		panic(fmt.Sprintf("input %q has wrong type: expected bool, got %T", name, v))
	}
	return val
}

func String(store lockstep.ValueReader, name string) string {
	v, ok := store.Get(name)
	if !ok {
		panic(fmt.Sprintf("input %q not found", name))
	}
	val, ok := v.(string)
	if !ok {
		panic(fmt.Sprintf("input %q has wrong type: expected string, got %T", name, v))
	}
	return val
}

func Val[T any](store lockstep.ValueReader, name string) T {
	v, ok := store.Get(name)
	if !ok {
		panic(fmt.Sprintf("input %q not found", name))
	}
	val, ok := v.(T)
	if !ok {
		panic(fmt.Sprintf("input %q has wrong type: expected %T, got %T", name, val, v))
	}
	return val
}
