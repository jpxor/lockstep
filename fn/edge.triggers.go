package fn

import "github.com/jpxor/lockstep"

// Rising edge trigger
func RTrig(
	state lockstep.StateStore,
	name string,
	in bool,
) bool {
	key := "__rtrig_prev_" + name

	prev := false
	if v, ok := state.Get(key); ok {
		prev = v.(bool)
	}

	state.Set(key, in)
	return in && !prev
}

// Falling edge trigger
func FTrig(
	state lockstep.StateStore,
	name string,
	in bool,
) bool {
	key := "__ftrig_prev_" + name

	prev := false
	if v, ok := state.Get(key); ok {
		prev = v.(bool)
	}

	state.Set(key, in)
	return !in && prev
}
