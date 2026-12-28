package interpreter

import (
	"errors"
	"math"

	"fortran1/internal/float704"
	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// noResult stands for the value of an operation that turned on a trigger. It
// passes through the rest of the expression, and an assignment then leaves
// its variable undefined. Ordinary 704 values are never NaN.
var noResult = math.NaN()

type triggers struct {
	tested syntax.Trigger // by some IF in the deck
	on     syntax.Trigger
}

func (t *triggers) target(op *syntax.TriggerIf) syntax.Branch {
	on := t.on&op.Trigger != 0
	t.on &^= op.Trigger
	if on {
		return op.Targets[0]
	}
	return op.Targets[1]
}

// withoutTriggers returns a view in which every event stops the program.
func (s storage) withoutTriggers() storage {
	s.triggers = nil
	return s
}

// arithmeticResult turns an event into triggers if the deck tests one of
// them. Any other failure is a diagnostic.
func (s storage) arithmeticResult(at source.Position, operator byte, value float64, err error) (float64, error) {
	if err == nil {
		return value, nil
	}
	event := triggersFor(operator, err)
	if s.triggers == nil || s.triggers.tested&event == 0 {
		return 0, runtimeFailure(at, err)
	}
	s.triggers.on |= event
	return noResult, nil
}

// triggersFor follows the tables in the 704 Manual of Operation, PDF page 23,
// for the result of an operation. Powers count as multiplications.
func triggersFor(operator byte, err error) syntax.Trigger {
	overflow, underflow := errors.Is(err, float704.ErrOverflow), errors.Is(err, float704.ErrUnderflow)
	switch {
	case errors.Is(err, float704.ErrDivide), errors.Is(err, errFixedDivide):
		return syntax.DivideCheck
	case operator == '/' && (overflow || underflow):
		return syntax.QuotientOverflow
	case overflow:
		return syntax.AccumulatorOverflow
	case underflow:
		return syntax.AccumulatorOverflow | syntax.QuotientOverflow
	default:
		return 0
	}
}
