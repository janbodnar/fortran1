package syntax

import "fortran1/internal/source"

const (
	tapeUnits = 10 // tape units that a statement can select
	drums     = 8
)

// Device is the external medium of a transfer and its form, text or words.
type Device uint8

const (
	CardReader Device = iota
	Printer
	CardPunch
	InputTape
	OutputTape
	InputWordTape
	OutputWordTape
	InputDrum
	OutputDrum
)

// Columns gives the longest formatted record of the medium (M PDF 28).
func (d Device) Columns() int {
	if d == CardReader || d == CardPunch {
		return 72
	}
	return 120
}

// Reads reports whether the transfer goes from the medium into storage.
func (d Device) Reads() bool {
	return d == CardReader || d == InputTape || d == InputWordTape || d == InputDrum
}

// Tape reports whether a formatted transfer names a tape unit.
func (d Device) Tape() bool { return d == InputTape || d == OutputTape }

// Drum reports whether the transfer names a drum and a location on it.
func (d Device) Drum() bool { return d == InputDrum || d == OutputDrum }

func (d Device) statement() string {
	return [...]string{"READ", "PRINT", "PUNCH", "READ INPUT TAPE", "WRITE OUTPUT TAPE",
		"READ TAPE", "WRITE TAPE", "READ DRUM", "WRITE DRUM"}[d]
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

func (p *parser) tapeUnit() (Expression, error) { return p.selector("tape unit", tapeUnits) }

// selector reads a constant from 1 through last or a variable. The value of a
// variable is checked when the statement runs.
func (p *parser) selector(description string, last int) (Expression, error) {
	if letter(p.peek()) {
		return p.variable()
	}
	at := p.position(p.next)
	number, err := p.numberBetween(description, 1, last)
	return Literal{Position: at, Value: number}, err
}

func (p *parser) wordTape(device Device) (*WordIO, error) {
	op := &WordIO{Device: device}
	var err error
	if op.Unit, err = p.tapeUnit(); err != nil {
		return nil, err
	}
	// Only READ TAPE may omit its list. It then skips one record or mark.
	if device == InputWordTape && p.peek() == 0 {
		return op, nil
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' and a list after tape unit")
	}
	op.Items, err = p.ioItems(false)
	return op, err
}

// drum reads a list of names. M PDF 34 allows no subscripts or implied DOs.
func (p *parser) drum(device Device) (*WordIO, error) {
	op := &WordIO{Device: device}
	var err error
	if op.Unit, err = p.selector("drum number", drums); err != nil {
		return nil, err
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' after drum number")
	}
	if letter(p.peek()) {
		op.Location, err = p.variable()
	} else {
		op.Location, err = p.unsigned("drum location")
	}
	if err != nil {
		return nil, err
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' and a list after drum location")
	}
	for {
		var item *Variable
		if p.peek() != '(' {
			if item, err = p.variable(); err != nil {
				return nil, err
			}
		}
		if p.peek() == '(' {
			return nil, p.malformed(p.next, device.statement()+" takes only names without subscripts")
		}
		op.Items = append(op.Items, item)
		if !p.take(",") {
			return op, nil
		}
	}
}

func (s *symbolTable) bindTapeUnit(unit Expression) error { return s.bindSelector(unit, "tape unit") }

func (s *symbolTable) bindSelector(value Expression, use string) error {
	if v, ok := value.(*Variable); ok {
		return s.switchVariable(v, use)
	}
	return nil
}

func (s *symbolTable) bindWordIO(op *WordIO, active *Loop) error {
	use := "tape unit"
	if op.Device.Drum() {
		use = "drum number"
	}
	if err := s.bindSelector(op.Unit, use); err != nil {
		return err
	}
	if err := s.bindSelector(op.Location, "drum location"); err != nil {
		return err
	}
	return s.bindIOItems(op.Device, op.Items, active, 0)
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
