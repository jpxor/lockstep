package fn

import (
	"time"

	"github.com/jpxor/lockstep"
)

// Pulse Timer: generates a pulse of specified duration on trigger
func TP(
	state lockstep.StateStore,
	name string,
	trigger bool,
	pulseTime time.Duration,
	dt time.Duration,
) bool {
	activeKey := "__tp_active_" + name
	elapsedKey := "__tp_elapsed_" + name

	active := false
	elapsed := time.Duration(0)

	if v, ok := state.Get(activeKey); ok {
		active = v.(bool)
	}
	if v, ok := state.Get(elapsedKey); ok {
		elapsed = v.(time.Duration)
	}

	// Start pulse on rising edge
	if trigger && !active {
		active = true
		elapsed = 0
	}

	// Advance timer
	if active {
		elapsed += dt
		if elapsed >= pulseTime {
			active = false
		}
	}

	state.Set(activeKey, active)
	state.Set(elapsedKey, elapsed)

	return active
}
