package timer

import (
	"time"

	"github.com/jpxor/lockstep"
)

type tofState struct {
	ET time.Duration
	Q  bool
}

func TOFF(
	state lockstep.StateStore,
	name string,
	in bool,
	pt time.Duration,
	dt time.Duration,
) bool {
	key := stateKey("tof", name)

	raw, ok := state.Get(key)
	var s *tofState
	if ok {
		s = raw.(*tofState)
	} else {
		s = &tofState{}
		state.Set(key, s)
	}

	if in {
		s.Q = true
		s.ET = 0
	} else {
		s.ET += dt
		if s.ET >= pt {
			s.Q = false
		}
	}

	return s.Q
}
