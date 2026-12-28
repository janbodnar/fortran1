package interpreter

import (
	"fmt"
	"math"

	"fortran1/internal/float704"
	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

func (s storage) evaluate(expr syntax.Expression) (float64, error) {
	return s.evaluateMode(expr, expr.Mode())
}

func (s storage) evaluateMode(expr syntax.Expression, mode syntax.Mode) (float64, error) {
	switch expr := expr.(type) {
	case syntax.Literal:
		return float64(expr.Value), nil
	case syntax.FloatLiteral:
		return expr.Value, nil
	case *syntax.Variable:
		return s.load(expr)
	case *syntax.Call:
		return s.call(expr)
	case syntax.Unary:
		value, err := s.evaluateMode(expr.Operand, mode)
		if expr.Operator == '-' && value != 0 {
			value = -value
		}
		return value, err
	case syntax.Binary:
		left, err := s.evaluateMode(expr.Left, mode)
		if err != nil {
			return 0, err
		}
		right, err := s.evaluateMode(expr.Right, mode)
		if err != nil {
			return 0, err
		}
		if math.IsNaN(left) || math.IsNaN(right) {
			return noResult, nil
		}
		if mode == syntax.Fixed {
			result, err := fixedBinary(expr.Operator, int64(left), int64(right))
			return s.arithmeticResult(expr.Position, expr.Operator, float64(result), err)
		}
		result, err := float704.Binary(expr.Operator, left, right)
		return s.arithmeticResult(expr.Position, expr.Operator, result, err)
	case syntax.Power:
		base, err := s.evaluateMode(expr.Base, mode)
		if err != nil {
			return 0, err
		}
		exponentMode := expr.Exponent.Mode()
		exponent, err := s.evaluateMode(expr.Exponent, exponentMode)
		if err != nil {
			return 0, err
		}
		if math.IsNaN(base) || math.IsNaN(exponent) {
			return noResult, nil
		}
		if mode == syntax.Fixed {
			return float64(fixedPower(int64(base), int64(exponent))), nil
		}
		if exponentMode == syntax.Floating {
			result, err := float704.RealPower(base, exponent)
			return s.arithmeticResult(expr.Position, '*', result, err)
		}
		result, err := float704.IntegerPower(base, int64(exponent), smallPowerLiteral(expr.Exponent))
		return s.arithmeticResult(expr.Position, '*', result, err)
	default:
		return 0, fmt.Errorf("unrecognized expression %T", expr)
	}
}

func smallPowerLiteral(exponent syntax.Expression) bool {
	if sign, ok := exponent.(syntax.Unary); ok && sign.Operator == '+' {
		exponent = sign.Operand
	}
	literal, ok := exponent.(syntax.Literal)
	return ok && literal.Value >= 1 && literal.Value <= 7
}

func runtimeFailure(at source.Position, err error) error {
	return &source.Diagnostic{Position: at, Kind: source.RuntimeFailure, Message: err.Error()}
}

func assignmentValue(op *syntax.Assignment, value float64) (float64, error) {
	if math.IsNaN(value) {
		return value, nil
	}
	if op.Target.Mode() == syntax.Fixed && op.Value.Mode() == syntax.Floating {
		var ok bool
		value, ok = truncateFixed(value)
		if !ok {
			return 0, &source.Diagnostic{
				Position: op.Target.Position, Kind: source.RuntimeFailure,
				Message: "floating-point result is outside the fixed-point assignment range",
			}
		}
	}
	return value, nil
}

func truncateFixed(value float64) (float64, bool) {
	value = math.Trunc(value)
	if value == 0 {
		return 0, true
	}
	return value, value > -fixedModulus && value < fixedModulus
}
