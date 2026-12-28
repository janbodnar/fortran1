package interpreter

import (
	"fmt"
	"io"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// console holds the operator's side of the 704 for one run. All lights are
// off at the start.
type console struct {
	display  io.Writer
	lights   [4]bool
	switches [6]bool
}

// show writes the number of a PAUSE or STOP as the five octal digits of the
// address field.
func (c *console) show(statement string, number int, at source.Position) error {
	if _, err := fmt.Fprintf(c.display, "%s %05o\n", statement, number); err != nil {
		return &source.Diagnostic{Position: at, Kind: source.HostIO, Message: "write console message", Cause: err}
	}
	return nil
}

func (c *console) setLight(number int) {
	if number == 0 {
		c.lights = [4]bool{}
		return
	}
	c.lights[number-1] = true
}

func (c *console) lightTarget(op *syntax.SenseLightIf) syntax.Branch {
	light := &c.lights[op.Number-1]
	on := *light
	*light = false
	if on {
		return op.Targets[0]
	}
	return op.Targets[1]
}

func (c *console) switchTarget(op *syntax.SenseSwitchIf) syntax.Branch {
	if c.switches[op.Number-1] {
		return op.Targets[0]
	}
	return op.Targets[1]
}
