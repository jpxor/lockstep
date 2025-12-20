package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jpxor/lockstep"
	"github.com/jpxor/lockstep/fn"
	"github.com/jpxor/lockstep/get"
	"github.com/jpxor/lockstep/set"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startTime := time.Now()

	engine := lockstep.NewEngine(100*time.Millisecond, log.Default())

	engine.AddInput(lockstep.NewPollInput(
		"start_btn",
		50*time.Millisecond,
		func(ctx context.Context) (bool, error) {
			// Pressed for ~100ms every second
			elapsed := time.Since(startTime).Milliseconds()
			return elapsed%1000 < 100, nil
		},
	))

	engine.AddInput(lockstep.NewPollInput(
		"stop_btn",
		50*time.Millisecond,
		func(ctx context.Context) (bool, error) {
			// simulate press once at 5s
			return time.Since(startTime) > 5*time.Second &&
					time.Since(startTime) < 5100*time.Millisecond,
				nil
		},
	))

	engine.AddOutput(lockstep.NewOutput(
		"motor_on",
		func(ctx context.Context, on bool) error {
			fmt.Printf("[%s] motor_on = %v\n",
				time.Now().Format("15:04:05.000"),
				on,
			)
			return nil
		},
	))

	engine.AppendOp(func(
		inputs lockstep.InputSnapshot,
		state lockstep.StateStore,
		outputs lockstep.OutputStore,
		dt time.Duration,
	) {
		startBtn := get.Bool(inputs, "start_btn")
		stopBtn := get.Bool(inputs, "stop_btn")

		start := fn.RTrig(state, "start", startBtn)
		stop := fn.RTrig(state, "stop", stopBtn)

		set.Bool(outputs, "motor_on", fn.SR(
			state,
			"motor_run",
			start,
			stop,
		))
	})

	engine.Start(ctx)
}
