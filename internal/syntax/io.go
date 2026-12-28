package syntax

import "fortran1/internal/source"

type IOItem interface {
	ioItem()
}

type ImpliedDO struct {
	Bounds *Loop
	Items  []IOItem
}

func (*Variable) ioItem()  {}
func (*ImpliedDO) ioItem() {}

func (p *parser) formattedIO(device Device) (*FormattedIO, error) {
	op := &FormattedIO{Device: device}
	var err error
	if device.Tape() {
		if op.Unit, err = p.tapeUnit(); err != nil {
			return nil, err
		}
		if !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' after tape unit")
		}
	}
	if op.Format, err = p.labelReference(); err != nil {
		return nil, err
	}
	if p.peek() == 0 {
		return op, nil
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' before I/O list")
	}
	op.Items, err = p.ioItems(false)
	return op, err
}

func (p *parser) ioItems(implied bool) ([]IOItem, error) {
	var items []IOItem
	for {
		if p.take("(") {
			body, err := p.ioItems(true)
			if err != nil {
				return nil, err
			}
			bounds, err := p.loopBounds()
			if err != nil {
				return nil, err
			}
			if !p.take(")") {
				return nil, p.malformed(p.next, "expected ')' after implied DO bounds")
			}
			items = append(items, &ImpliedDO{Bounds: bounds, Items: body})
		} else {
			value, err := p.reference()
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		if !p.take(",") {
			if implied {
				return nil, p.malformed(p.next, "expected ',' and implied DO index")
			}
			return items, nil
		}
		if implied && p.atImpliedBounds() {
			return items, nil
		}
	}
}

func (p *parser) atImpliedBounds() bool {
	if !letter(p.peek()) {
		return false
	}
	return p.char(p.nameEnd()) == '='
}

func bindIO(s *symbolTable, program *Program, labels map[int]source.Position, op *FormattedIO, active *Loop) error {
	if err := s.bindTapeUnit(op.Unit); err != nil {
		return err
	}
	format, exists := program.Formats[op.Format.Value]
	if !exists {
		if _, exists := labels[op.Format.Value]; exists {
			return invalid(op.Format.Position, "label %d is not a FORMAT statement", op.Format.Value)
		}
		return invalid(op.Format.Position, "undefined FORMAT label %d", op.Format.Value)
	}
	return s.bindIOItems(op.Device, op.Items, active, formatModes(format.Fields))
}

func formatModes(fields []Field) uint8 {
	var modes uint8
	for _, field := range fields {
		if field.Numeric() {
			modes |= 1 << field.Mode()
		}
		modes |= formatModes(field.Group)
	}
	return modes
}

// bindIOItems also checks the modes against the FORMAT. Words need no check,
// so their transfers pass no modes.
func (s *symbolTable) bindIOItems(device Device, items []IOItem, active *Loop, modes uint8) error {
	for _, item := range items {
		switch v := item.(type) {
		case *Variable:
			if array := s.arrays[v.Name]; array != nil && len(v.Subscripts) == 0 {
				v.Array = array
			} else if err := s.reference(v); err != nil {
				return err
			}
			if modes == 1<<Fixed && v.Mode() != Fixed {
				return invalid(v.Position, "I FORMAT requires a fixed-point %s item", device.statement())
			}
			if modes == 1<<Floating && v.Mode() != Floating {
				return invalid(v.Position, "E or F FORMAT requires a floating-point %s item", device.statement())
			}
		case *ImpliedDO:
			loop := v.Bounds
			if err := s.bindLoopBounds(loop); err != nil {
				return err
			}
			loop.Parent = active
			if err := s.bindIOItems(device, v.Items, loop, modes); err != nil {
				return err
			}
		}
	}
	return nil
}
