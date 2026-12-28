package syntax

import "fortran1/internal/source"

// maxSharedCells bounds arrays and EQUIVALENCE storage together. It is the
// size of the 704's address space. Other variables do not count.
const maxSharedCells = 1 << 15

// location names one cell of an EQUIVALENCE group. Number 1 is the cell of a
// simple variable or the first cell of an array.
type location struct {
	name   *Variable
	number int
}

func (p *parser) equivalence() ([][]location, error) {
	var groups [][]location
	for {
		if !p.take("(") {
			return nil, p.malformed(p.next, "expected '(' before EQUIVALENCE names")
		}
		var group []location
		for {
			entry, err := p.location()
			if err != nil {
				return nil, err
			}
			group = append(group, entry)
			if !p.take(",") {
				break
			}
		}
		if len(group) == 1 {
			return nil, p.malformed(p.next, "EQUIVALENCE needs at least two names in parentheses")
		}
		if !p.take(")") {
			return nil, p.malformed(p.next, "expected ',' or ')' after EQUIVALENCE name")
		}
		groups = append(groups, group)
		if !p.take(",") {
			return groups, nil
		}
	}
}

func (p *parser) location() (location, error) {
	name, err := p.variable()
	if err != nil || !p.take("(") {
		return location{name: name, number: 1}, err
	}
	number, err := p.unsigned("EQUIVALENCE location")
	if err != nil {
		return location{}, err
	}
	if number.Value == 0 {
		return location{}, invalid(number.Position, "EQUIVALENCE location must be positive")
	}
	if p.peek() == ',' {
		return location{}, p.malformed(p.next, "EQUIVALENCE takes one location number, also for a matrix")
	}
	if !p.take(")") {
		return location{}, p.malformed(p.next, "expected ')' after EQUIVALENCE location")
	}
	return location{name: name, number: number.Value}, nil
}

// block is a run of storage. Names joined by EQUIVALENCE are in one block.
type block struct {
	members []*member
	joined  bool
	at      source.Position // the first name that EQUIVALENCE joined
}

type member struct {
	name   string
	size   int
	offset int // from the block's origin, may be negative
	block  *block
	base   *int
	limit  source.Position // where to report an array that does not fit
}

// layoutStorage gives every array and simple variable its address. Arrays
// come first in the order of their declaration.
func (s *symbolTable) layoutStorage(program *Program, groups [][]location) error {
	for _, group := range groups {
		for _, entry := range group {
			if s.arrays[entry.name.Name] != nil {
				continue
			}
			if err := s.variable(entry.name); err != nil {
				return err
			}
		}
	}
	program.Symbols = s.names
	program.Addresses = make([]int, len(s.names))

	var members []*member
	byName := make(map[string]*member)
	add := func(m *member) {
		m.block = &block{members: []*member{m}}
		members = append(members, m)
		byName[m.name] = m
	}
	for _, array := range program.Arrays {
		add(&member{name: array.Name, size: array.Size, base: &array.Base, limit: s.extents[array.Name]})
	}
	for slot, name := range s.names {
		add(&member{name: name, size: 1, base: &program.Addresses[slot]})
	}
	for _, group := range groups {
		if err := joinGroup(group, byName); err != nil {
			return err
		}
	}

	shared := 0
	placed := make(map[*block]bool)
	for _, m := range members {
		b := m.block
		if placed[b] {
			continue
		}
		placed[b] = true
		first, end := b.span()
		if b.joined || m.limit != (source.Position{}) {
			shared += end - first
			if shared > maxSharedCells {
				if b.joined {
					return invalid(b.at, "EQUIVALENCE storage exceeds the %d-cell limit", maxSharedCells)
				}
				return invalid(m.limit, "DIMENSION for %s exceeds the %d-cell array storage limit", m.name, maxSharedCells)
			}
		}
		for _, inner := range b.members {
			*inner.base = program.Cells + inner.offset - first
		}
		program.Cells += end - first
	}
	return nil
}

// joinGroup moves the blocks of a group so that its locations coincide.
func joinGroup(group []location, byName map[string]*member) error {
	first := byName[group[0].name.Name]
	for _, entry := range group[1:] {
		m := byName[entry.name.Name]
		// A joined block keeps the origin of the first name, so the target
		// stays valid while the group grows.
		target := first.offset + group[0].number - entry.number
		if m.block == first.block {
			if m.offset != target {
				return invalid(entry.name.Position, "EQUIVALENCE puts %s in two different places", entry.name.Name)
			}
			continue
		}
		shift := target - m.offset
		moved := m.block
		for _, other := range moved.members {
			other.offset += shift
			other.block = first.block
		}
		first.block.members = append(first.block.members, moved.members...)
		if !first.block.joined {
			first.block.joined, first.block.at = true, group[0].name.Position
		}
	}
	return nil
}

func (b *block) span() (first, end int) {
	first, end = b.members[0].offset, b.members[0].offset+b.members[0].size
	for _, m := range b.members[1:] {
		first, end = min(first, m.offset), max(end, m.offset+m.size)
	}
	return first, end
}

// checkControlWrites rejects statements that store into the index or a
// parameter of an active DO, under its own name or an EQUIVALENCE name. The
// interpreter checks array elements, whose address depends on subscripts.
func checkControlWrites(program *Program) error {
	for _, instruction := range program.Instructions {
		active := instruction.Range
		var err error
		switch op := instruction.Op.(type) {
		case *Assignment:
			err = program.checkWrite(active, op.Target, "assignment to")
		case *Assign:
			err = program.checkWrite(active, op.Target, "ASSIGN redefines")
		case *Loop:
			err = program.checkWrite(active, op.Index, "DO redefines")
		case *FormattedIO:
			err = program.checkIOWrites(op.Device, op.Items, active)
		case *WordIO:
			err = program.checkIOWrites(op.Device, op.Items, active)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) checkIOWrites(device Device, items []IOItem, active *Loop) error {
	for _, item := range items {
		var err error
		switch v := item.(type) {
		case *Variable:
			if device.Reads() {
				err = p.checkWrite(active, v, device.statement()+" redefines")
			}
		case *ImpliedDO:
			err = p.checkWrite(active, v.Bounds.Index, "DO redefines")
			if err == nil {
				err = p.checkIOWrites(device, v.Items, v.Bounds)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) checkWrite(active *Loop, v *Variable, action string) error {
	if v.Array != nil {
		return nil
	}
	control, role := p.Control(active, p.Addresses[v.Slot])
	switch {
	case control == nil:
		return nil
	case control.Name == v.Name:
		return invalid(v.Position, "%s active DO %s %s", action, role, v.Name)
	default:
		return invalid(v.Position, "%s %s, which shares storage with active DO %s %s", action, v.Name, role, control.Name)
	}
}

// Control returns the index or parameter that a DO of the nest keeps at an
// address, with its role, or nil.
func (p *Program) Control(active *Loop, address int) (control *Variable, role string) {
	for loop := active; loop != nil; loop = loop.Parent {
		if p.Addresses[loop.Index.Slot] == address {
			return loop.Index, "index"
		}
		for _, operand := range loop.parameters() {
			if v, ok := operand.(*Variable); ok && p.Addresses[v.Slot] == address {
				return v, "parameter"
			}
		}
	}
	return nil, ""
}
