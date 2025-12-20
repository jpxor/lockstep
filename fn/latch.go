package fn

import "github.com/jpxor/lockstep"

// Set-Reset Latch
func SR(
	state lockstep.StateStore,
	name string,
	set bool,
	reset bool,
) bool {
	key := "__sr_" + name

	// Default state is FALSE
	val := false
	if v, ok := state.Get(key); ok {
		val = v.(bool)
	}

	if reset {
		val = false
	} else if set {
		val = true
	}

	state.Set(key, val)
	return val
}

// Reset-Set Latch
func RS(
	state lockstep.StateStore,
	name string,
	set bool,
	reset bool,
) bool {
	key := "__rs_" + name

	// Default state is FALSE
	val := false
	if v, ok := state.Get(key); ok {
		val = v.(bool)
	}

	if set {
		val = true
	} else if reset {
		val = false
	}

	state.Set(key, val)
	return val
}
