package interpreter

import (
	"bufio"
	"fmt"
	"io"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// Tapes holds the ten tape units of the 704 for one run. Unit n is Tapes[n-1].
type Tapes [10]Tape

// Tape is a list of records and end-of-file marks. The next operation takes
// place at position.
type Tape struct {
	blocks   []block
	position int
}

type block struct {
	record string
	words  []cell // the contents of a binary record, nil for a decimal one
	mark   bool   // an end-of-file mark, not a record
}

// Load replaces the contents of a tape with one decimal record per line. The
// tape is left at its beginning.
func (t *Tape) Load(name string, records io.Reader) error {
	*t = Tape{}
	input := bufio.NewReader(records)
	for {
		at := source.Position{File: name, Card: len(t.blocks) + 1, Column: 1}
		line, err := readLine(input, syntax.InputTape.Columns())
		switch fault := err.(type) {
		case nil:
			t.blocks = append(t.blocks, block{record: line})
		case *lineFault:
			at.Column = fault.column
			return &source.Diagnostic{Position: at, Kind: source.HostIO, Message: "load tape record: " + fault.Error()}
		default:
			if err == io.EOF {
				return nil
			}
			return &source.Diagnostic{Position: at, Kind: source.HostIO, Message: "load tape record", Cause: err}
		}
	}
}

// Save writes the records before the first end-of-file mark, one per line. It
// refuses a binary record, which has no characters.
func (t *Tape) Save(file io.Writer) error {
	for i, block := range t.blocks {
		if block.mark {
			return nil
		}
		if block.words != nil {
			return fmt.Errorf("record %d is binary", i+1)
		}
		if err := writeRecord(file, block.record); err != nil {
			return err
		}
	}
	return nil
}

// write puts a block at the position. Everything after it is lost, since the
// reel holds nothing usable beyond the last block written.
func (t *Tape) write(b block) {
	t.blocks = append(t.blocks[:t.position], b)
	t.position++
}

// next moves the tape over one block and returns it.
func (t *Tape) next(unit int) (block, error) {
	if t.position == len(t.blocks) {
		return block{}, fmt.Errorf("tape %d has no more records", unit)
	}
	t.position++
	return t.blocks[t.position-1], nil
}

// nextRecord is next for a statement that needs data and not a file mark.
func (t *Tape) nextRecord(unit int, binary bool) (block, error) {
	next, err := t.next(unit)
	switch {
	case err != nil:
		return next, err
	case next.mark:
		return next, fmt.Errorf("end of file on tape %d", unit)
	case binary && next.words == nil:
		return next, fmt.Errorf("tape %d, record %d is decimal, not binary", unit, t.recordNumber())
	case !binary && next.words != nil:
		return next, fmt.Errorf("tape %d, record %d is binary, not decimal", unit, t.recordNumber())
	}
	return next, nil
}

func (t *Tape) control(action syntax.TapeAction) {
	switch action {
	case syntax.EndFile:
		t.write(block{mark: true})
	case syntax.Rewind:
		t.position = 0
	case syntax.Backspace:
		t.position = max(0, t.position-1)
	}
}

// recordNumber counts the records up to the position, without the marks.
func (t *Tape) recordNumber() int {
	number := 0
	for _, block := range t.blocks[:t.position] {
		if !block.mark {
			number++
		}
	}
	return number
}

func (s storage) tapeUnit(unit syntax.Expression) (int, error) {
	return s.selector(unit, "tape unit", 1, len(Tapes{}))
}

// selector evaluates a unit, a drum number or a drum location.
func (s storage) selector(value syntax.Expression, use string, first, last int) (int, error) {
	if constant, ok := value.(syntax.Literal); ok {
		return constant.Value, nil
	}
	variable := value.(*syntax.Variable)
	number, err := s.load(variable)
	if err != nil {
		return 0, err
	}
	if int(number) < first || int(number) > last {
		return 0, variableFailure(variable, "%s %s is %d, outside %d through %d", use, variable.Name, int(number), first, last)
	}
	return int(number), nil
}
