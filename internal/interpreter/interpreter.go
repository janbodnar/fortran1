// Package interpreter runs the supported FORTRAN I forms.
package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"math"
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

	// Punch opens the card punch after the deck has passed all source checks.
	// Without it, a deck that contains PUNCH does not start.
	Punch func() (io.Writer, error)

	// Tapes keeps its records after the run. The units are empty if nil.
	Tapes *Tapes

	// Switches holds sense switches 1 through 6. True means down.
	Switches [6]bool
}

// RunConfig runs a deck with the given devices.
func RunConfig(name string, deck io.Reader, config Config) error {
	if config.Data == nil {
		config.Data = strings.NewReader("")
	}
	if config.Console == nil {
		config.Console = io.Discard
	}
	if config.Tapes == nil {
		config.Tapes = new(Tapes)
	}
	statements, err := source.ReadDeck(name, deck)
	if err != nil {
		return err
	}
	program, err := syntax.Parse(statements)
	if err != nil {
		return err
	}
	var punch io.Writer
	switch {
	case config.Punch != nil:
		if punch, err = config.Punch(); err != nil {
			return err
		}
	case program.Punch.Card != 0:
		return &source.Diagnostic{Position: program.Punch, Kind: source.HostIO, Message: "PUNCH needs the option --punch"}
	}
	return execute(program, config, punch)
}

func execute(program *syntax.Program, config Config, punch io.Writer) error {
	variables := storage{
		program:  program,
		cells:    make([]cell, program.Cells),
		triggers: &triggers{tested: program.Tested},
	}
	control := loopControl{variables: variables}
	ioState := formattedIO{
		input:   bufio.NewReader(config.Data),
		printer: config.Printer,
		punch:   punch,
		tapes:   config.Tapes,
		text:    make(map[*syntax.Field]string),
	}
	words := wordIO{tapes: config.Tapes}
	console := console{display: config.Console, switches: config.Switches}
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
			address, err := variables.locate(op.Target)
			if err != nil {
				return err
			}
			if err := variables.checkElementWrite(instruction.Range, op.Target, address); err != nil {
				return err
			}
			if math.IsNaN(value) {
				variables.cells[address].clear()
			} else {
				variables.cells[address].store(op.Target.Mode(), value)
			}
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
			value, err := variables.withoutTriggers().evaluate(op.Value)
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
			variables.scalar(op.Target).assign(op.Label.Value)
		case *syntax.FormattedIO:
			if err := ioState.transfer(instruction, op, program.Formats[op.Format.Value], variables); err != nil {
				return err
			}
		case *syntax.WordIO:
			if err := words.transfer(instruction, op, variables); err != nil {
				return err
			}
		case *syntax.TapeControl:
			unit, err := variables.tapeUnit(op.Unit)
			if err != nil {
				return err
			}
			config.Tapes[unit-1].control(op.Action)
		case *syntax.SenseLightIf:
			target := console.lightTarget(op)
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case *syntax.SenseSwitchIf:
			target := console.switchTarget(op)
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case *syntax.TriggerIf:
			target := variables.triggers.target(op)
			if err := control.transfer(program, pc, target); err != nil {
				return err
			}
			pc = target.PC
			continue
		case syntax.SenseLight:
			console.setLight(op.Number)
		case syntax.Pause:
			if err := console.show("PAUSE", op.Number, op.Position); err != nil {
				return err
			}
		case syntax.Stop:
			if !op.Numbered {
				return nil
			}
			return console.show("STOP", op.Number, op.Position)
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
