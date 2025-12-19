package fn

import (
	"time"

	"github.com/jpxor/lockstep"
	"github.com/jpxor/lockstep/timer"
)

func MinOnTime(
	state lockstep.StateStore,
	name string,
	request bool,
	minTime time.Duration,
	dt time.Duration,
) bool {
	return timer.TOFF(
		state,
		"minon_"+name,
		request,
		minTime,
		dt,
	)
}

func MaxOnTime(
	state lockstep.StateStore,
	name string,
	request bool,
	maxTime time.Duration,
	dt time.Duration,
) bool {
	timedOut := timer.TON(
		state,
		"maxon_"+name,
		request,
		maxTime,
		dt,
	)

	return request && !timedOut
}
