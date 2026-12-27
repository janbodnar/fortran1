// Package interpreter runs the initial fixed-point FORTRAN I subset.
package interpreter

import (
	"fmt"
	"io"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// Run reads and binds the entire source deck before writing any printer records.
// Each invocation starts with fresh variable and loop state.
func Run(name string, deck io.Reader, printer io.Writer) error {
	statements, err := source.ReadDeck(name, deck)
	if err != nil {
		return err
	}
	program, err := syntax.Parse(statements)
	if err != nil {
		return err
	}
	return execute(program, printer)
}

func execute(program *syntax.Program, printer io.Writer) error {
	variables := make(storage, len(program.Symbols))
	var loop *syntax.Loop
	var loopPC int
	for pc := 0; pc < len(program.Instructions); pc++ {
		instruction := program.Instructions[pc]
		switch op := instruction.Op.(type) {
		case *syntax.Assignment:
			value, err := variables.evaluate(op.Value)
			if err != nil {
				return err
			}
			variables[op.Target.Slot] = cell{value: value, defined: true}
		case *syntax.Loop:
			loop, loopPC = op, pc
			variables[op.Index.Slot] = cell{value: int64(op.First.Value), defined: true}
		case syntax.Continue:
			if loop == nil || pc != loop.End {
				continue
			}
			index := &variables[loop.Index.Slot]
			if index.value < int64(loop.Last.Value) {
				index.value++
				pc = loopPC
			} else {
				*index = cell{}
				loop = nil
			}
		case *syntax.Print:
			value, err := variables.load(op.Value)
			if err != nil {
				return err
			}
			format := program.Formats[op.Format.Value]
			record, err := integerRecord(value, format.Width)
			if err != nil {
				return &source.Diagnostic{
					Position: instruction.Position, Kind: source.RuntimeFailure, Message: err.Error(),
				}
			}
			if err := writeRecord(printer, record); err != nil {
				return &source.Diagnostic{
					Position: instruction.Position, Kind: source.HostIO, Message: "write printer record", Cause: err,
				}
			}
		case syntax.Stop:
			return nil
		}
	}
	// The binder guarantees a final STOP in every executable program.
	return fmt.Errorf("instruction sequence ended without STOP")
}
