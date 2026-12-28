package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

type cell struct {
	value   float64
	defined bool
	label   bool // value is a statement label from ASSIGN, not a number
	version uint64
}

type storage struct {
	scalars   []cell
	arrays    []cell
	arguments []float64
	triggers  *triggers // nil where an event must stop the program
}

func (c *cell) store(value float64, defined bool) {
	*c = cell{value: value, defined: defined, version: c.version + 1}
}

func (c *cell) assign(label int) {
	*c = cell{value: float64(label), label: true, version: c.version + 1}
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
		return 0, undefined(variable, cell)
	}
	return cell.value, nil
}

func undefined(variable *syntax.Variable, cell *cell) error {
	if cell.label {
		return variableFailure(variable, "variable %s holds statement label %d", variable.Name, int(cell.value))
	}
	kind := "variable"
	if variable.Array != nil {
		kind = "array element"
	}
	return variableFailure(variable, "undefined %s %s", kind, variable.Name)
}

func variableFailure(variable *syntax.Variable, format string, args ...any) error {
	return &source.Diagnostic{
		Position: variable.Position,
		Kind:     source.RuntimeFailure,
		Message:  fmt.Sprintf(format, args...),
	}
}
