package fn

import (
	"time"

	"github.com/jpxor/lockstep"
)

func MinOnTime(
	state lockstep.StateStore,
	name string,
	request bool,
	minTime time.Duration,
	dt time.Duration,
) bool {
	return TOFF(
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
	timedOut := TON(
		state,
		"maxon_"+name,
		request,
		maxTime,
		dt,
	)
	return request && !timedOut
}
