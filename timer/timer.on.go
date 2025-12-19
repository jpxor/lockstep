package timer

import (
	"fmt"
	"time"

	"github.com/jpxor/lockstep"
)

func stateKey(kind, name string) string {
	return fmt.Sprintf("__timer_%s_%s", kind, name)
}

type tonState struct {
	ET time.Duration
	Q  bool
}

func TON(
	state lockstep.StateStore,
	name string,
	in bool,
	pt time.Duration,
	dt time.Duration,
) bool {
	key := stateKey("ton", name)

	raw, ok := state.Get(key)
	var s *tonState
	if ok {
		s = raw.(*tonState)
	} else {
		s = &tonState{}
		state.Set(key, s)
	}

	if in {
		s.ET += dt
		if s.ET >= pt {
			s.Q = true
		}
	} else {
		s.ET = 0
		s.Q = false
	}

	return s.Q
}
