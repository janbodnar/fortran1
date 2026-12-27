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
	scalars []cell
	arrays  []cell
}

func (c *cell) store(value float64, defined bool) {
	*c = cell{value: value, defined: defined, version: c.version + 1}
}

func (s storage) load(variable *syntax.Variable) (float64, error) {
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
