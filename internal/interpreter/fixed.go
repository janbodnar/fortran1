package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

const fixedModulus = 32768

type cell struct {
	value   int64
	defined bool
	version uint64
}

type storage struct {
	scalars []cell
	arrays  []cell
}

func (c *cell) store(value int64, defined bool) {
	*c = cell{value: value, defined: defined, version: c.version + 1}
}

func (s storage) load(variable *syntax.Variable) (int64, error) {
	cell, err := s.locate(variable)
	if err != nil {
		return 0, err
	}
	if !cell.defined {
		kind := "variable"
		if variable.Array != nil {
			kind = "array element"
		}
		return 0, &source.Diagnostic{
			Position: variable.Position,
			Kind:     source.RuntimeFailure,
			Message:  fmt.Sprintf("undefined %s %s", kind, variable.Name),
		}
	}
	return cell.value, nil
}

func (s storage) evaluate(expr syntax.Expression) (int64, error) {
	switch expr := expr.(type) {
	case syntax.Literal:
		return int64(expr.Value), nil
	case *syntax.Variable:
		return s.load(expr)
	case syntax.Unary:
		value, err := s.evaluate(expr.Operand)
		if expr.Operator == '-' {
			value = -value
		}
		return value, err
	case syntax.Binary:
		left, err := s.evaluate(expr.Left)
		if err != nil {
			return 0, err
		}
		right, err := s.evaluate(expr.Right)
		if err != nil {
			return 0, err
		}
		return fixedBinary(expr, left, right)
	default:
		return 0, fmt.Errorf("unrecognized expression %T", expr)
	}
}

func fixedBinary(expr syntax.Binary, left, right int64) (int64, error) {
	var result int64
	switch expr.Operator {
	case '+':
		result = left + right
	case '-':
		result = left - right
	case '*':
		result = left * right
	case '/':
		if right == 0 {
			return 0, &source.Diagnostic{
				Position: expr.Position, Kind: source.RuntimeFailure, Message: "division by zero",
			}
		}
		result = left / right
	default:
		return 0, fmt.Errorf("unrecognized operator %q", expr.Operator)
	}
	// Go's remainder retains the dividend's sign and uses a single zero.
	return result % fixedModulus, nil
}
