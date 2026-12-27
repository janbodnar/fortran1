package syntax

import "fortran1/internal/source"

// Array describes contiguous storage in declaration order. The first
// subscript varies fastest as the offset increases.
type Array struct {
	Name string
	Base int
	Size int
	Axes []Axis
}

type Axis struct {
	Extent int
	Stride int
}

// Subscript is a constant or the restricted form Scale*Index + Offset.
type Subscript struct {
	Position source.Position
	Index    *Variable
	Scale    int
	Offset   int
}

type dimension struct {
	name    *Variable
	extents []Literal
}

const maxArrayCells = 1 << 15

func (p *parser) dimension() ([]dimension, error) {
	var declarations []dimension
	for {
		name, err := p.variable()
		if err != nil {
			return nil, err
		}
		if !p.take("(") {
			return nil, p.malformed(p.next, "expected '(' before DIMENSION extents")
		}
		extents, err := arrayAxes(p, func() (Literal, error) {
			return p.unsigned("DIMENSION extent")
		})
		if err != nil {
			return nil, err
		}
		declarations = append(declarations, dimension{name, extents})
		if !p.take(",") {
			return declarations, nil
		}
	}
}

func (p *parser) reference(functionFeature string) (*Variable, error) {
	v, err := p.variable()
	if err != nil || !p.take("(") {
		return v, err
	}
	if functionLike(v.Name) {
		return nil, p.unsupported(p.next-1, functionFeature+" "+v.Name)
	}
	v.Subscripts, err = arrayAxes(p, p.subscript)
	return v, err
}

func functionLike(name string) bool {
	return len(name) >= 4 && name[len(name)-1] == 'F'
}

func arrayAxes[T any](p *parser, axis func() (T, error)) ([]T, error) {
	var axes []T
	for {
		if len(axes) == 3 {
			return nil, p.malformed(p.next, "an array may have at most three dimensions")
		}
		item, err := axis()
		if err != nil {
			return nil, err
		}
		axes = append(axes, item)
		if p.take(")") {
			return axes, nil
		}
		if !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' or ')' after array axis")
		}
	}
}

func (p *parser) subscript() (Subscript, error) {
	sub := Subscript{Position: p.position(p.next), Scale: 1}
	if digit(p.peek()) {
		constant, err := p.unsigned("subscript constant")
		if err != nil {
			return sub, err
		}
		if !p.take("*") {
			sub.Offset = constant.Value
			return sub, nil
		}
		sub.Scale = constant.Value
	}
	index, err := p.variable()
	if err != nil {
		return sub, err
	}
	sub.Index = index
	sign := p.peek()
	if sign == '+' || sign == '-' {
		p.next++
		constant, err := p.unsigned("subscript displacement")
		if err != nil {
			return sub, err
		}
		sub.Offset = constant.Value
		if sign == '-' {
			sub.Offset = -sub.Offset
		}
	}
	return sub, nil
}

func (s *symbolTable) declare(program *Program, decl dimension) error {
	v := decl.name
	if functionLike(v.Name) {
		return invalid(v.Position, "array name %s with four or more characters cannot end in F", v.Name)
	}
	if s.arrays[v.Name] != nil {
		return invalid(v.Position, "duplicate DIMENSION for %s", v.Name)
	}
	if _, used := s.slots[v.Name]; used {
		return invalid(v.Position, "DIMENSION for %s must precede its first use", v.Name)
	}
	if !fixedName(v.Name) {
		return unavailable(v.Position, "floating-point array "+v.Name)
	}
	layout := &Array{Name: v.Name, Base: program.ArrayCells, Size: 1}
	for _, extent := range decl.extents {
		if extent.Value == 0 {
			return invalid(extent.Position, "DIMENSION extent must be positive")
		}
		if layout.Size > (maxArrayCells-layout.Base)/extent.Value {
			return invalid(extent.Position, "DIMENSION for %s exceeds the %d-cell array storage limit", v.Name, maxArrayCells)
		}
		layout.Axes = append(layout.Axes, Axis{Extent: extent.Value, Stride: layout.Size})
		layout.Size *= extent.Value
	}
	program.Arrays = append(program.Arrays, layout)
	program.ArrayCells += layout.Size
	s.arrays[v.Name] = layout
	return nil
}
