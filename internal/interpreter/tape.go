package interpreter

import (
	"bufio"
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
	mark   bool // an end-of-file mark, not a record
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

// Save writes the records before the first end-of-file mark, one per line.
func (t *Tape) Save(file io.Writer) error {
	for _, block := range t.blocks {
		if block.mark {
			return nil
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

// tapeUnit evaluates the unit number of a tape statement.
func (s storage) tapeUnit(unit syntax.Expression) (int, error) {
	if constant, ok := unit.(syntax.Literal); ok {
		return constant.Value, nil
	}
	variable := unit.(*syntax.Variable)
	value, err := s.load(variable)
	if err != nil {
		return 0, err
	}
	number := int(value)
	if number < 1 || number > len(Tapes{}) {
		return 0, variableFailure(variable, "tape unit %s is %d, outside 1 through %d", variable.Name, number, len(Tapes{}))
	}
	return number, nil
}
