package main

import (
	"context"
	"log"
	"math/rand/v2"
	"time"

	"github.com/jpxor/lockstep"
	"github.com/jpxor/lockstep/fn"
	"github.com/jpxor/lockstep/get"
	"github.com/jpxor/lockstep/set"
)

func main() {

	// Create engine with 500ms scan period
	engine := lockstep.NewEngine(500*time.Millisecond, log.Default())

	// -----------------------------
	// Input: temperature (polled)
	// -----------------------------
	engine.AddInput(lockstep.NewPollInput(
		"temp_c",
		500*time.Millisecond,
		func(ctx context.Context) (float64, error) {
			return readTemperature(), nil
		},
	))

	// -----------------------------
	// Output: heater relay
	// -----------------------------
	engine.AddOutput(lockstep.NewOutput(
		"heater_on",
		func(ctx context.Context, on bool) error {
			return switchRelay(on)
		},
	))

	// -----------------------------
	// Control logic
	// -----------------------------
	engine.AppendOp(func(
		inputs lockstep.InputSnapshot,
		state lockstep.StateStore,
		outputs lockstep.OutputStore,
		dt time.Duration,
	) {
		const setpoint = 21.0

		temp := get.Float64(inputs, "temp_c")
		request := temp < setpoint

		heater_on := fn.MinOnTime(
			state,
			"heater_on",
			request,
			2*time.Second,
			dt,
		)

		heater_on = fn.MaxOnTime(
			state,
			"heater_on",
			heater_on,
			30*time.Second,
			dt,
		)

		set.Bool(outputs, "heater_on", heater_on)
	})

	// Start engine (blocking)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	engine.Start(ctx)
}

// Simulated temperature sensor reading
func readTemperature() float64 {
	return 18.0 + rand.Float64()*(28-18)
}

// Simulated heater relay switching
func switchRelay(active bool) error {
	log.Printf("heater_on = %v\n", active)
	return nil
}
