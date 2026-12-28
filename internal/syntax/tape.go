package syntax

import "fortran1/internal/source"

// tapeUnits is the number of tape units that a statement can select.
const tapeUnits = 10

// Device is the external medium of a formatted transfer.
type Device uint8

const (
	CardReader Device = iota
	Printer
	CardPunch
	InputTape
	OutputTape
)

// Columns gives the longest record of the medium (M PDF 28).
func (d Device) Columns() int {
	if d == CardReader || d == CardPunch {
		return 72
	}
	return 120
}

// Reads reports whether the transfer goes from the medium into storage.
func (d Device) Reads() bool { return d == CardReader || d == InputTape }

// Tape reports whether the statement names a tape unit.
func (d Device) Tape() bool { return d == InputTape || d == OutputTape }

func (d Device) statement() string {
	return [...]string{"READ", "PRINT", "PUNCH", "READ INPUT TAPE", "WRITE OUTPUT TAPE"}[d]
}

// TapeAction moves a tape or marks the end of a file on it.
type TapeAction uint8

const (
	EndFile TapeAction = iota
	Rewind
	Backspace
)

type TapeControl struct {
	Action TapeAction
	Unit   Expression
}

func (*TapeControl) operation() {}

func (p *parser) tapeControl(action TapeAction) (*TapeControl, error) {
	unit, err := p.tapeUnit()
	return &TapeControl{Action: action, Unit: unit}, err
}

// tapeUnit reads a constant from 1 through 10 or a variable. The value of a
// variable is checked when the statement runs.
func (p *parser) tapeUnit() (Expression, error) {
	if letter(p.peek()) {
		return p.variable()
	}
	at := p.position(p.next)
	number, err := p.numberBetween("tape unit", 1, tapeUnits)
	return Literal{Position: at, Value: number}, err
}

func (s *symbolTable) bindTapeUnit(unit Expression) error {
	if v, ok := unit.(*Variable); ok {
		return s.switchVariable(v, "tape unit")
	}
	return nil
}

// firstPunch locates the first PUNCH, or returns a zero position.
func firstPunch(instructions []Instruction) source.Position {
	for _, instruction := range instructions {
		if op, ok := instruction.Op.(*FormattedIO); ok && op.Device == CardPunch {
			return instruction.Position
		}
	}
	return source.Position{}
}
