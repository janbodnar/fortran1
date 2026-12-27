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

func (p *parser) formattedIO(read bool) (*FormattedIO, error) {
	format, err := p.labelReference()
	if err != nil {
		return nil, err
	}
	op := &FormattedIO{Format: format, Read: read}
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
			value, err := p.reference("function in an I/O list")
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
	end := p.next + 1
	for letter(p.char(end)) || digit(p.char(end)) {
		end++
	}
	return p.char(end) == '='
}

func bindIO(s *symbolTable, program *Program, labels map[int]source.Position, op *FormattedIO, active *Loop) error {
	format, exists := program.Formats[op.Format.Value]
	if !exists {
		if _, exists := labels[op.Format.Value]; exists {
			return invalid(op.Format.Position, "label %d is not a FORMAT statement", op.Format.Value)
		}
		return invalid(op.Format.Position, "undefined FORMAT label %d", op.Format.Value)
	}
	return s.bindIOItems(op, op.Items, active, formatModes(format.Fields))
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

func (s *symbolTable) bindIOItems(op *FormattedIO, items []IOItem, active *Loop, modes uint8) error {
	for _, item := range items {
		switch v := item.(type) {
		case *Variable:
			if array := s.arrays[v.Name]; array != nil && len(v.Subscripts) == 0 {
				v.Array = array
			} else if err := s.reference(v); err != nil {
				return err
			}
			if op.Read && v.Array == nil {
				if err := checkDOControlWrite(active, v, "READ redefines"); err != nil {
					return err
				}
			}
			if modes == 1<<Fixed && v.Mode() != Fixed {
				return invalid(v.Position, "I FORMAT requires a fixed-point %s item", op.name())
			}
			if modes == 1<<Floating && v.Mode() != Floating {
				return invalid(v.Position, "E or F FORMAT requires a floating-point %s item", op.name())
			}
		case *ImpliedDO:
			loop := v.Bounds
			if err := s.bindLoopBounds(loop, active); err != nil {
				return err
			}
			loop.Parent = active
			if err := s.bindIOItems(op, v.Items, loop, modes); err != nil {
				return err
			}
		}
	}
	return nil
}

func (op *FormattedIO) name() string {
	if op.Read {
		return "READ"
	}
	return "PRINT"
}
