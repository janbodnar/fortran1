package interpreter

import (
	"fmt"
	"math"
	"slices"

	"fortran1/internal/float704"
	"fortran1/internal/syntax"
)

func (s storage) call(call *syntax.Call) (float64, error) {
	args := make([]float64, len(call.Arguments))
	for i, expr := range call.Arguments {
		value, err := s.evaluate(expr)
		if err != nil {
			return 0, err
		}
		args[i] = value
	}

	var value float64
	var err error
	if call.Definition != nil {
		// Copy the storage view so the callee has fresh dummy slots and
		// continues to read the same program variables as the caller.
		s.arguments = args
		value, err = s.evaluate(call.Definition.Body)
		if err != nil {
			return 0, err
		}
	} else {
		if slices.ContainsFunc(args, math.IsNaN) {
			return noResult, nil
		}
		value, err = runRoutine(call, args)
		if err != nil {
			// Only the remainders raise an event here. They end in a subtraction.
			return s.arithmeticResult(call.Position, '-', 0, fmt.Errorf("%s: %w", call.Name, err))
		}
	}
	if math.IsNaN(value) {
		return noResult, nil
	}

	if call.Mode() == syntax.Fixed {
		var ok bool
		value, ok = truncateFixed(value)
		if !ok {
			return 0, runtimeFailure(call.Position, fmt.Errorf("%s: result is outside the fixed-point range", call.Name))
		}
	}
	if value == 0 {
		return 0, nil
	}
	return value, nil
}

func runRoutine(call *syntax.Call, args []float64) (float64, error) {
	first := args[0]
	switch call.Routine {
	case syntax.Absolute:
		return math.Abs(first), nil
	case syntax.Truncate:
		return math.Trunc(first), nil
	case syntax.Convert:
		return first, nil
	case syntax.Remainder:
		if call.Mode() == syntax.Floating {
			return float704.Remainder(first, args[1])
		}
		divisor := int64(args[1])
		if divisor == 0 {
			return 0, fmt.Errorf("fixed-point %w", errFixedDivide)
		}
		return float64(int64(first) % divisor), nil
	case syntax.Largest:
		for _, value := range args[1:] {
			first = max(first, value)
		}
		return first, nil
	case syntax.Smallest:
		for _, value := range args[1:] {
			first = min(first, value)
		}
		return first, nil
	case syntax.Sign:
		return math.Copysign(math.Abs(first), args[1]), nil
	case syntax.SquareRoot:
		return float704.SquareRoot(first)
	default:
		return 0, fmt.Errorf("unrecognized routine")
	}
}
