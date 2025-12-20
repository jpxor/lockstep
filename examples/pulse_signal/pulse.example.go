package main

import (
	"context"
	"log"
	"time"

	"github.com/jpxor/lockstep"
	"github.com/jpxor/lockstep/fn"
	"github.com/jpxor/lockstep/get"
	"github.com/jpxor/lockstep/set"
)

func main() {

	// Create engine with 100ms scan period
	engine := lockstep.NewEngine(100*time.Millisecond, log.Default())

	// -----------------------------
	// Input: button presses (polled)
	// -----------------------------
	engine.AddInput(lockstep.NewPollInput(
		"button_press",
		99*time.Millisecond,
		func(ctx context.Context) (bool, error) {
			return readButton(), nil
		},
	))

	// -----------------------------
	// Outputs
	// -----------------------------
	engine.AddOutput(lockstep.NewOutput(
		"pulse_signal",
		func(ctx context.Context, on bool) error {
			return set_led_state("pulse_signal", on)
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
		button_press := get.Bool(inputs, "button_press")
		pulse_signal := fn.TP(
			state,
			"button_press_pulse",
			button_press,
			500*time.Millisecond,
			dt,
		)
		set.Bool(outputs, "pulse_signal", pulse_signal)
	})

	// Start engine (blocking)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	engine.Start(ctx)
}

// Simulated button press reading
func readButton() bool {
	time := time.Now().UnixNano()
	if time%1_000_000_000 < 500_000_000 {
		return false
	}
	return true
}

// Simulated LED switching
func set_led_state(name string, active bool) error {
	log.Printf("%s = %v\n", name, active)
	return nil
}
