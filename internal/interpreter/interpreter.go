// Package interpreter runs the supported FORTRAN I forms.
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
	variables := storage{
		scalars: make([]cell, len(program.Symbols)),
		arrays:  make([]cell, program.ArrayCells),
	}
	control := loopControl{variables: variables}
	for pc := 0; pc < len(program.Instructions); {
		instruction := program.Instructions[pc]
		switch op := instruction.Op.(type) {
		case *syntax.Assignment:
			value, err := variables.evaluate(op.Value)
			if err != nil {
				return err
			}
			value, err = assignmentValue(op, value)
			if err != nil {
				return err
			}
			target, err := variables.locate(op.Target)
			if err != nil {
				return err
			}
			target.store(value, true)
		case *syntax.Loop:
			if err := control.start(op); err != nil {
				return err
			}
		case *syntax.GoTo:
			if err := control.transfer(program, pc, op.Target); err != nil {
				return err
			}
			pc = op.Target.PC
			continue
		case *syntax.ArithmeticIf:
			value, err := variables.evaluate(op.Value)
			if err != nil {
				return err
			}
			target := arithmeticTarget(op, value)
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case *syntax.Print:
			value, err := variables.load(op.Value)
			if err != nil {
				return err
			}
			format := program.Formats[op.Format.Value]
			record, err := integerRecord(int64(value), format.Width)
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
		pc = control.advance(pc)
	}
	// The binder requires the last executable statement to stop or transfer.
	return fmt.Errorf("instruction sequence fell through its last statement")
}

func arithmeticTarget(op *syntax.ArithmeticIf, value float64) syntax.Branch {
	switch {
	case value < 0:
		return op.Targets[0]
	case value > 0:
		return op.Targets[2]
	default:
		return op.Targets[1]
	}
}
