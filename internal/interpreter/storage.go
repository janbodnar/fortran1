package interpreter

import (
	"fmt"

	"fortran1/internal/float704"
	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// cell is one word of storage. EQUIVALENCE can give it names of both modes,
// so it records the mode of the number that was stored last.
type cell struct {
	value   float64
	mode    syntax.Mode
	defined bool
	label   bool // value is a statement label from ASSIGN, not a number
	version uint64
}

type storage struct {
	program   *syntax.Program
	cells     []cell
	arguments []float64
	triggers  *triggers // nil where an event must stop the program
}

func (c *cell) store(mode syntax.Mode, value float64) {
	*c = cell{value: value, mode: mode, defined: true, version: c.version + 1}
}

func (c *cell) clear() {
	*c = cell{version: c.version + 1}
}

func (c *cell) assign(label int) {
	*c = cell{value: float64(label), label: true, version: c.version + 1}
}

func (s storage) load(variable *syntax.Variable) (float64, error) {
	if variable.Dummy {
		return s.arguments[variable.Slot], nil
	}
	address, err := s.locate(variable)
	if err != nil {
		return 0, err
	}
	return s.read(variable, address)
}

// read returns the number at an address in the mode of the variable. A number
// that was stored in the other mode is decoded again from its 704 word.
func (s storage) read(variable *syntax.Variable, address int) (float64, error) {
	cell, err := s.word(variable, address)
	if err != nil {
		return 0, err
	}
	kind := storageKind(variable)
	if cell.mode == variable.Mode() {
		return cell.value, nil
	}
	if variable.Mode() == syntax.Fixed {
		word := float704.FloatWord(cell.value)
		if value, ok := word.Fixed(); ok {
			return float64(value), nil
		}
		return 0, variableFailure(variable, "%s %s holds the word %s, which is not a fixed-point number", kind, variable.Name, word)
	}
	word := float704.FixedWord(int64(cell.value))
	if value, ok := word.Float(); ok {
		return value, nil
	}
	return 0, variableFailure(variable, "%s %s holds the word %s, which is not a floating-point number", kind, variable.Name, word)
}

// word returns the cell at an address, whatever the mode of its number.
func (s storage) word(variable *syntax.Variable, address int) (cell, error) {
	word := s.cells[address]
	if word.label {
		return cell{}, variableFailure(variable, "variable %s holds statement label %d", variable.Name, int(word.value))
	}
	if !word.defined {
		return cell{}, variableFailure(variable, "undefined %s %s", storageKind(variable), variable.Name)
	}
	return word, nil
}

func storageKind(variable *syntax.Variable) string {
	if variable.Array != nil {
		return "array element"
	}
	return "variable"
}

func (s storage) scalar(variable *syntax.Variable) *cell {
	return &s.cells[s.program.Addresses[variable.Slot]]
}

// checkElementWrite stops a store into an array element that shares storage
// with a control variable of an active DO. The binder checks other variables.
func (s storage) checkElementWrite(active *syntax.Loop, variable *syntax.Variable, address int) error {
	if variable.Array == nil {
		return nil
	}
	control, role := s.program.Control(active, address)
	if control == nil {
		return nil
	}
	return variableFailure(variable, "element of %s shares storage with active DO %s %s", variable.Name, role, control.Name)
}

func variableFailure(variable *syntax.Variable, format string, args ...any) error {
	return &source.Diagnostic{
		Position: variable.Position,
		Kind:     source.RuntimeFailure,
		Message:  fmt.Sprintf(format, args...),
	}
}
