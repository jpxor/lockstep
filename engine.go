package lockstep

import (
	"context"
	"log"
	"time"
)

type Engine struct {
	timestep time.Duration

	inputs  *ValueStore
	state   *ValueStore
	outputs *ValueStore

	inputsList  []Input
	outputsList []Output
	ops         []Op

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
	e.ops = append(e.ops, op)
}

func (e *Engine) Start(ctx context.Context) {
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
		op(inputSnap, e.state, e.outputs, e.timestep)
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
