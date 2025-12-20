package lockstep

import (
	"context"
	"fmt"
	"log"
	"time"
)

type NamedOp struct {
	name  string
	apply Op
}

type Engine struct {
	timestep time.Duration

	inputs  *ValueStore
	state   *ValueStore
	outputs *ValueStore

	inputsList  []Input
	outputsList []Output
	ops         []NamedOp

	inputsValidated bool

	logger *log.Logger
}

func NewEngine(timestep time.Duration, logger *log.Logger) *Engine {
	if logger == nil {
		logger = log.Default()
	}
	return &Engine{
		timestep: timestep,
		inputs:   NewValueStore(),
		state:    NewValueStore(),
		outputs:  NewValueStore(),
		logger:   logger,
	}
}

func (e *Engine) AddInput(in Input) {
	e.inputsList = append(e.inputsList, in)
}

func (e *Engine) AddOutput(out Output) {
	e.outputsList = append(e.outputsList, out)
}

func (e *Engine) AppendOp(op Op) {
	e.ops = append(e.ops, NamedOp{"", op})
}

func (e *Engine) AppendNamedOp(name string, op Op) {
	e.ops = append(e.ops, NamedOp{name, op})
}

func (e *Engine) Start(ctx context.Context) {
	// set default op name if not provided
	// based on index
	for i, op := range e.ops {
		if op.name == "" {
			op.name = "op_" + fmt.Sprint(i)
		}
	}

	// start inputs processing
	for _, in := range e.inputsList {
		in.Start(ctx, e.inputs, e.logger)
	}

	ticker := time.NewTicker(e.timestep)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			e.logger.Println("engine stopped")
			return
		case <-ticker.C:
			e.runScan(ctx)
		}
	}
}

func (e *Engine) runScan(ctx context.Context) {
	start := time.Now()

	inputSnap := e.inputs.Snapshot()

	if !e.validateInputs(inputSnap) {
		e.logger.Println("skipping scan: waiting for all inputs")
		return
	}

	e.outputs.Clear()

	for _, op := range e.ops {
		namespacedState := e.state.Namespace(op.name)
		op.apply(inputSnap, namespacedState, e.outputs, e.timestep)
	}

	if !e.validateOutputs(e.outputs) {
		e.logger.Fatal("invalid outputs detected, aborting")
		return
	}

	for _, out := range e.outputsList {
		out.Commit(ctx, e.outputs)
	}

	if d := time.Since(start); d > e.timestep {
		e.logger.Printf("scan overrun: %v", d)
	}
}

func (e *Engine) validateInputs(inputSnap InputSnapshot) bool {
	if e.inputsValidated {
		return true
	}
	for _, in := range e.inputsList {
		if _, ok := inputSnap.Get(in.Name()); !ok {
			return false
		}
	}
	e.inputsValidated = true
	return true
}

func (e *Engine) validateOutputs(outputs OutputStore) bool {
	valid := true
	definedOutputs := make(map[string]bool)

	for _, out := range e.outputsList {
		definedOutputs[out.Name()] = true
		if _, ok := outputs.Get(out.Name()); !ok && !out.Optional() {
			e.logger.Printf("error: required output '%s' has not been set", out.Name())
			valid = false
		}
	}
	for name := range e.outputs.values {
		if _, ok := definedOutputs[name]; !ok {
			e.logger.Printf("error: output '%s' has been set but is not defined", name)
			valid = false
		}
	}
	return valid
}
