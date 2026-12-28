package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

const drumWords = 2048

// drum is one logical drum. Its locations start undefined on every run.
type drum [drumWords]cell

// wordIO moves cells as they are. A number keeps the mode in which it was
// stored, and a name of the other mode decodes its 704 word later.
type wordIO struct {
	tapes *Tapes
	drums [8]*drum // nil until a drum is used
}

func (w *wordIO) transfer(card syntax.Instruction, op *syntax.WordIO, variables storage) error {
	switch op.Device {
	case syntax.InputWordTape:
		return w.readTape(card, op, variables)
	case syntax.OutputWordTape:
		return w.writeTape(card, op, variables)
	}
	return w.drum(card, op, variables)
}

func (w *wordIO) readTape(card syntax.Instruction, op *syntax.WordIO, variables storage) error {
	unit, err := variables.tapeUnit(op.Unit)
	if err != nil {
		return err
	}
	tape := &w.tapes[unit-1]
	if len(op.Items) == 0 {
		if _, err := tape.next(unit); err != nil {
			return wordFailure(card, "%s", err)
		}
		return nil
	}
	record, err := tape.nextRecord(unit, true)
	if err != nil {
		return wordFailure(card, "%s", err)
	}
	next := 0
	return variables.walkIO(op.Items, card.Range, func(active *syntax.Loop, v *syntax.Variable, address int) error {
		if next == len(record.words) {
			return wordFailure(card, "list is longer than the %d-word record %d on tape %d", next, tape.recordNumber(), unit)
		}
		next++
		return variables.storeWord(active, v, address, record.words[next-1])
	})
}

func (w *wordIO) writeTape(card syntax.Instruction, op *syntax.WordIO, variables storage) error {
	unit, err := variables.tapeUnit(op.Unit)
	if err != nil {
		return err
	}
	var words []cell
	err = variables.walkIO(op.Items, card.Range, func(_ *syntax.Loop, v *syntax.Variable, address int) error {
		word, err := variables.word(v, address)
		words = append(words, word)
		return err
	})
	if err != nil {
		return err
	}
	w.tapes[unit-1].write(block{words: words})
	return nil
}

// drum moves whole variables and arrays in natural order (M PDF 35). Addendum
// IX changes the order only for the other statements.
func (w *wordIO) drum(card syntax.Instruction, op *syntax.WordIO, variables storage) error {
	number, err := variables.selector(op.Unit, "drum number", 1, len(w.drums))
	if err != nil {
		return err
	}
	location, err := variables.selector(op.Location, "drum location", 0, fixedModulus-1)
	if err != nil {
		return err
	}
	if w.drums[number-1] == nil {
		w.drums[number-1] = new(drum)
	}
	words := w.drums[number-1]
	for _, item := range op.Items {
		v := item.(*syntax.Variable)
		first, size := 0, 1
		if v.Array != nil {
			first, size = v.Array.Base, v.Array.Size
		} else {
			first = variables.program.Addresses[v.Slot]
		}
		for address := first; address < first+size; address++ {
			// The address counter of a drum has 11 bits (H PDF 37).
			location %= drumWords
			if op.Device.Reads() {
				word := words[location]
				if !word.defined {
					return wordFailure(card, "drum %d has no word at location %d", number, location)
				}
				if err := variables.storeWord(card.Range, v, address, word); err != nil {
					return err
				}
			} else {
				word, err := variables.word(v, address)
				if err != nil {
					return err
				}
				words[location] = word
			}
			location++
		}
	}
	return nil
}

func (s storage) storeWord(active *syntax.Loop, v *syntax.Variable, address int, word cell) error {
	if err := s.checkElementWrite(active, v, address); err != nil {
		return err
	}
	s.cells[address].store(word.mode, word.value)
	return nil
}

func wordFailure(card syntax.Instruction, format string, args ...any) error {
	return &source.Diagnostic{Position: card.Position, Kind: source.RuntimeFailure, Message: fmt.Sprintf(format, args...)}
}
