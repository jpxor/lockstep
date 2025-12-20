package fn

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
