package interpreter

import (
	"fmt"
	"slices"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

type loopFrame struct {
	loop       *syntax.Loop
	last, step int64
}

type excursion struct {
	from     int
	frames   []loopFrame
	versions []uint64
}

type loopControl struct {
	variables storage
	active    []loopFrame
	away      map[*syntax.Loop]excursion
}

func (c *loopControl) start(loop *syntax.Loop) error {
	first, frame, err := c.variables.doFrame(loop)
	if err != nil {
		return err
	}
	if loop.Parent == nil {
		delete(c.away, loop)
	}
	c.active = append(c.active, frame)
	c.variables.scalar(loop.Index).store(syntax.Fixed, float64(first))
	return nil
}

func (s storage) doFrame(loop *syntax.Loop) (int64, loopFrame, error) {
	first, err := s.doParameter(loop.First, "start", 1)
	if err != nil {
		return 0, loopFrame{}, err
	}
	last, err := s.doParameter(loop.Last, "limit", first)
	if err != nil {
		return 0, loopFrame{}, err
	}
	step, err := s.doParameter(loop.Increment, "increment", 1)
	if err != nil {
		return 0, loopFrame{}, err
	}
	return first, loopFrame{loop: loop, last: last, step: step}, nil
}

func (s storage) doParameter(expr syntax.Expression, name string, minimum int64) (int64, error) {
	value, err := s.evaluate(expr)
	if err != nil {
		return 0, err
	}
	if int64(value) >= minimum {
		return int64(value), nil
	}
	var at source.Position
	switch expr := expr.(type) {
	case syntax.Literal:
		at = expr.Position
	case *syntax.Variable:
		at = expr.Position
	}
	message := "DO " + name + " must be positive"
	if name == "limit" {
		message = fmt.Sprintf("DO limit must be positive and at least its start (%d)", minimum)
	}
	return 0, &source.Diagnostic{Position: at, Kind: source.RuntimeFailure, Message: message}
}

// advance runs only after a non-transfer statement. A shared terminal is
// executed once before testing the innermost and then any enclosing DOs.
func (c *loopControl) advance(pc int) int {
	for len(c.active) > 0 {
		top := len(c.active) - 1
		frame := c.active[top]
		if pc != frame.loop.End {
			break
		}
		index := c.variables.scalar(frame.loop.Index)
		next := int64(index.value) + frame.step
		if next <= frame.last {
			index.store(syntax.Fixed, float64(next))
			return frame.loop.Header + 1
		}
		index.clear()
		c.active = c.active[:top]
	}
	return pc + 1
}

func (s storage) computedTarget(op *syntax.ComputedGoTo) (syntax.Branch, error) {
	value, err := s.load(op.Index)
	if err != nil {
		return syntax.Branch{}, err
	}
	i := int(value)
	if i < 1 || i > len(op.Targets) {
		return syntax.Branch{}, variableFailure(op.Index,
			"computed GO TO variable %s is %d, outside 1 through %d", op.Index.Name, i, len(op.Targets))
	}
	return op.Targets[i-1], nil
}

func (s storage) assignedTarget(op *syntax.AssignedGoTo) (syntax.Branch, error) {
	cell := s.scalar(op.Variable)
	if !cell.label {
		return syntax.Branch{}, variableFailure(op.Variable, "GO TO variable %s has no assigned label", op.Variable.Name)
	}
	label := int(cell.value)
	for _, target := range op.Targets {
		if target.Label.Value == label {
			return target, nil
		}
	}
	return syntax.Branch{}, variableFailure(op.Variable,
		"label %d assigned to %s is not in the GO TO list", label, op.Variable.Name)
}

func (c *loopControl) transfer(program *syntax.Program, from int, target syntax.Branch) error {
	fromRoot := program.Instructions[from].Range.Root()
	toRoot := program.Instructions[target.PC].Range.Root()
	if fromRoot == toRoot {
		// Intra-nest exits discard only the frames whose ranges are left.
		for len(c.active) > 0 && !c.active[len(c.active)-1].loop.Contains(target.PC) {
			c.active = c.active[:len(c.active)-1]
		}
		return nil
	}
	if fromRoot != nil && target.PC != fromRoot.Header {
		if c.away == nil {
			c.away = make(map[*syntax.Loop]excursion)
		}
		versions := make([]uint64, len(fromRoot.ControlSlots))
		for i, slot := range fromRoot.ControlSlots {
			versions[i] = c.variables.cells[program.Addresses[slot]].version
		}
		c.away[fromRoot] = excursion{from: from, frames: slices.Clone(c.active), versions: versions}
	}
	c.active = c.active[:0]
	if toRoot == nil {
		return nil
	}

	saved, ok := c.away[toRoot]
	if !ok || !program.SameDOPart(saved.from, target.PC) {
		return &source.Diagnostic{
			Position: target.Label.Position,
			Kind:     source.RuntimeFailure,
			Message:  fmt.Sprintf("illegal return into DO range at label %d", target.Label.Value),
		}
	}
	for i, slot := range toRoot.ControlSlots {
		if c.variables.cells[program.Addresses[slot]].version != saved.versions[i] {
			return &source.Diagnostic{
				Position: target.Label.Position,
				Kind:     source.RuntimeFailure,
				Message:  fmt.Sprintf("DO control variable %s redefined before return", program.Symbols[slot]),
			}
		}
	}
	delete(c.away, toRoot)
	c.active = append(c.active, saved.frames...)
	return nil
}
