package set

import (
	"github.com/jpxor/lockstep"
)

func Float64(store lockstep.ValueWriter, name string, val float64) {
	store.Set(name, val)
}

func Bool(store lockstep.ValueWriter, name string, val bool) {
	store.Set(name, val)
}
