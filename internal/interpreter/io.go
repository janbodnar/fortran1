package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

type formattedIO struct {
	input   *bufio.Reader
	card    int
	printer io.Writer
	punch   io.Writer
	tapes   *Tapes
	text    map[*syntax.Field]string
}

type transfer struct {
	*formattedIO
	at         source.Position
	device     syntax.Device
	unit       int   // tape unit, or zero
	tape       *Tape // nil unless the device is a tape
	scale      int
	column     int
	current    string
	inputReady bool
	output     strings.Builder
	emitted    bool
}

func (f *formattedIO) transfer(card syntax.Instruction, op *syntax.FormattedIO, format *syntax.Format, variables storage) error {
	t := transfer{formattedIO: f, at: card.Position, device: op.Device}
	if op.Device.Tape() {
		unit, err := variables.tapeUnit(op.Unit)
		if err != nil {
			return err
		}
		t.unit, t.tape = unit, &f.tapes[unit-1]
	}
	cursor := formatCursor{outer: fieldCursor{fields: format.Fields}}
	canRevert := hasNumericField(format.Fields[format.Reversion:])
	if len(op.Items) != 0 && !canRevert && !hasNumericField(format.Fields[:format.Reversion]) {
		return t.failure("FORMAT reversion has no numeric field")
	}
	err := variables.walkIO(op.Items, card.Range, func(active *syntax.Loop, v *syntax.Variable, address int) error {
		field, err := t.nextNumeric(&cursor)
		if err != nil {
			return err
		}
		if field == nil {
			if !canRevert {
				return t.failure("FORMAT reversion has no numeric field")
			}
			if t.inputReady || t.output.Len() != 0 {
				if err := t.endRecord(); err != nil {
					return err
				}
			}
			cursor.outer = fieldCursor{fields: format.Fields, index: format.Reversion}
			field, err = t.nextNumeric(&cursor)
			if err != nil {
				return err
			}
		}
		if op.Device.Reads() {
			if err := variables.checkElementWrite(active, v, address); err != nil {
				return err
			}
		}
		return t.number(field, variables, v, address)
	})
	if err != nil {
		return err
	}

	// Addendum X, as corrected: after list exhaustion, process control and
	// Hollerith fields up to the next numeric field or the end of the format.
	if _, err := t.nextNumeric(&cursor); err != nil {
		return err
	}
	if !op.Device.Reads() && (t.output.Len() != 0 || !t.emitted) {
		return t.endRecord()
	}
	return nil
}

func (t *transfer) nextNumeric(cursor *formatCursor) (*syntax.Field, error) {
	for {
		field := cursor.next()
		if field == nil || field.Numeric() {
			return field, nil
		}
		switch field.Kind {
		case '/':
			if err := t.endRecord(); err != nil {
				return nil, err
			}
		case 'P':
			t.scale = field.Scale
		case 'H':
			if err := t.hollerith(field); err != nil {
				return nil, err
			}
		}
	}
}

func (t *transfer) number(field *syntax.Field, variables storage, v *syntax.Variable, address int) error {
	if field.Mode() != v.Mode() {
		return &source.Diagnostic{
			Kind: source.RuntimeFailure, Position: v.Position,
			Message: fmt.Sprintf("%c FORMAT mode does not match %s", field.Kind, v.Name),
		}
	}
	if t.device.Reads() {
		return t.readNumber(field, &variables.cells[address])
	}
	value, err := variables.read(v, address)
	if err != nil {
		return err
	}
	text, err := printNumber(field, t.scale, value)
	if err != nil {
		return t.failure("%s", err)
	}
	return t.appendField(text)
}

func (t *transfer) hollerith(field *syntax.Field) error {
	if t.device.Reads() {
		value, err := t.inputField(field.Width)
		if err != nil {
			return err
		}
		t.text[field] = value
		return nil
	}
	value, read := t.text[field]
	if !read {
		value = field.Text
	}
	return t.appendField(value)
}

func (t *transfer) appendField(value string) error {
	if limit := t.device.Columns(); t.output.Len()+len(value) > limit {
		return t.failure("%s record exceeds %d columns", t.medium(), limit)
	}
	t.output.WriteString(value)
	return nil
}

func (t *transfer) endRecord() error {
	if t.device.Reads() {
		if err := t.ensureRecord(); err != nil {
			return err
		}
		t.current = ""
		t.inputReady = false
		t.column = 0
		return nil
	}
	if err := t.writeOutput(t.output.String()); err != nil {
		return &source.Diagnostic{Position: t.at, Kind: source.HostIO, Message: "write " + t.medium() + " record", Cause: err}
	}
	t.output.Reset()
	t.emitted = true
	return nil
}

func (t *transfer) writeOutput(record string) error {
	switch t.device {
	case syntax.CardPunch:
		return writeRecord(t.punch, record)
	case syntax.OutputTape:
		t.tape.write(block{record: record})
		return nil
	}
	return writeRecord(t.printer, record)
}

func (t *transfer) medium() string {
	switch t.device {
	case syntax.CardReader:
		return "data"
	case syntax.CardPunch:
		return "punch"
	case syntax.InputTape, syntax.OutputTape:
		return "tape"
	}
	return "printer"
}

func (t *transfer) failure(format string, args ...any) error {
	return &source.Diagnostic{Position: t.at, Kind: source.RuntimeFailure, Message: fmt.Sprintf(format, args...)}
}
