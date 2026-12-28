// Package interpreter runs the supported FORTRAN I forms.
package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// Run reads and binds the entire source deck before writing any printer records.
// Each invocation starts with fresh variable and loop state.
func Run(name string, deck io.Reader, printer io.Writer) error {
	return RunWithData(name, deck, strings.NewReader(""), printer)
}

// RunWithData keeps card input separate from the source deck.
func RunWithData(name string, deck, data io.Reader, printer io.Writer) error {
	return RunConfig(name, deck, Config{Data: data, Printer: printer})
}

// Config connects one run to the devices around the 704.
type Config struct {
	Data    io.Reader // data cards, empty if nil
	Printer io.Writer
	Console io.Writer // operator messages, discarded if nil
}

// RunConfig runs a deck with the given devices.
func RunConfig(name string, deck io.Reader, config Config) error {
	if config.Data == nil {
		config.Data = strings.NewReader("")
	}
	if config.Console == nil {
		config.Console = io.Discard
	}
	statements, err := source.ReadDeck(name, deck)
	if err != nil {
		return err
	}
	program, err := syntax.Parse(statements)
	if err != nil {
		return err
	}
	return execute(program, config)
}

func execute(program *syntax.Program, config Config) error {
	variables := storage{
		scalars: make([]cell, len(program.Symbols)),
		arrays:  make([]cell, program.ArrayCells),
	}
	control := loopControl{variables: variables}
	ioState := formattedIO{
		input:   bufio.NewReader(config.Data),
		printer: config.Printer,
		text:    make(map[*syntax.Field]string),
	}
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
		case *syntax.ComputedGoTo:
			target, err := variables.computedTarget(op)
			if err != nil {
				return err
			}
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case *syntax.AssignedGoTo:
			target, err := variables.assignedTarget(op)
			if err != nil {
				return err
			}
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case *syntax.Assign:
			variables.scalars[op.Target.Slot].assign(op.Label.Value)
		case *syntax.FormattedIO:
			if err := ioState.transfer(instruction.Position, op, program.Formats[op.Format.Value], variables); err != nil {
				return err
			}
		case syntax.Stop:
			return displayStop(config.Console, op)
		}
		pc = control.advance(pc)
	}
	// The binder requires the last executable statement to stop or transfer.
	return fmt.Errorf("instruction sequence fell through its last statement")
}

// displayStop reports a numbered STOP the way the 704 console showed it.
func displayStop(console io.Writer, op syntax.Stop) error {
	if !op.Numbered {
		return nil
	}
	if _, err := fmt.Fprintf(console, "STOP %05o\n", op.Number); err != nil {
		return &source.Diagnostic{Position: op.Position, Kind: source.HostIO, Message: "write console message", Cause: err}
	}
	return nil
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
