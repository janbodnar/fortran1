package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

type cell struct {
	value   float64
	defined bool
	version uint64
}

type storage struct {
	scalars   []cell
	arrays    []cell
	arguments []float64
}

func (c *cell) store(value float64, defined bool) {
	*c = cell{value: value, defined: defined, version: c.version + 1}
}

func (s storage) load(variable *syntax.Variable) (float64, error) {
	if variable.Dummy {
		return s.arguments[variable.Slot], nil
	}
	cell, err := s.locate(variable)
	if err != nil {
		return 0, err
	}
	if !cell.defined {
		return 0, undefined(variable)
	}
	return cell.value, nil
}

func undefined(variable *syntax.Variable) error {
	kind := "variable"
	if variable.Array != nil {
		kind = "array element"
	}
	return &source.Diagnostic{
		Position: variable.Position,
		Kind:     source.RuntimeFailure,
		Message:  fmt.Sprintf("undefined %s %s", kind, variable.Name),
	}
}
