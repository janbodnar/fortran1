package syntax

import "fortran1/internal/source"

type Format struct {
	Fields    []Field
	Reversion int // top-level index of the last group, or zero
}

// Field describes a numeric or Hollerith field, a record break (/), a
// scale change (P), or a repeated group ( ).
type Field struct {
	Kind     byte
	Position source.Position
	Width    int
	Decimals int
	Repeat   int
	Scale    int
	Text     string
	Group    []Field
}

func (f Field) Numeric() bool {
	return f.Kind == 'I' || f.Kind == 'F' || f.Kind == 'E'
}

func (f Field) Mode() Mode {
	if f.Kind == 'I' {
		return Fixed
	}
	return Floating
}

func (p *parser) formatSpec() (*Format, error) {
	fields, err := p.formatFields(false)
	if err != nil {
		return nil, err
	}
	spec := &Format{Fields: fields}
	for i, field := range fields {
		if field.Kind == '(' {
			spec.Reversion = i
		}
	}
	return spec, nil
}

func (p *parser) formatFields(group bool) ([]Field, error) {
	var fields []Field
	for {
		field, err := p.formatField(group)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
		if p.take(")") {
			return fields, nil
		}
		separator := p.take(",")
		if separator || field.Kind == '/' || field.Kind == 'H' || field.Kind == 'P' || p.peek() == '/' {
			continue
		}
		return nil, p.malformed(p.next, "expected ',' or ')' in FORMAT")
	}
}

func (p *parser) formatField(group bool) (Field, error) {
	start := p.next
	field := Field{Position: p.position(start), Repeat: 1}
	sign := 0
	switch {
	case p.take("-"):
		sign = -1
	case p.take("+"):
		sign = 1
	}
	hasCount := digit(p.peek())
	count := 1
	if hasCount || sign != 0 {
		n, err := p.unsigned("FORMAT count")
		if err != nil {
			return field, err
		}
		count = n.Value
	}

	field.Kind = p.peek()
	if sign != 0 && field.Kind != 'P' {
		return field, p.malformed(start, "signed FORMAT count requires P")
	}
	if field.Kind == 'P' {
		if !hasCount {
			return field, p.malformed(start, "P requires a scale factor")
		}
		p.next++
		field.Scale = count
		if sign < 0 {
			field.Scale = -count
		}
		return field, nil
	}
	if count == 0 {
		return field, p.malformed(start, "FORMAT count must be positive")
	}
	switch field.Kind {
	case '(':
		if group {
			return field, p.malformed(start, "FORMAT permits only one level of groups")
		}
		p.next++
		field.Repeat = count
		var err error
		field.Group, err = p.formatFields(true)
		return field, err
	case '/':
		if hasCount {
			return field, p.malformed(start, "use consecutive slashes for blank FORMAT records")
		}
		p.next++
		return field, nil
	case 'H':
		if !hasCount || count > len(p.Text)-p.next-1 {
			return field, p.malformed(start, "Hollerith requires a count and matching text")
		}
		p.next++
		field.Width = count
		field.Text = p.Text[p.next : p.next+count]
		p.next += count
		return field, nil
	case 'I', 'F', 'E':
		p.next++
		field.Repeat = count
		width, err := p.unsigned("FORMAT width")
		if err != nil {
			return field, err
		}
		if width.Value < 1 || width.Value > 120 {
			return field, invalid(width.Position, "FORMAT width must be from 1 through 120")
		}
		field.Width = width.Value
		if field.Kind == 'I' {
			return field, nil
		}
		if !p.take(".") {
			return field, p.malformed(p.next, "expected '.' before FORMAT precision")
		}
		decimals, err := p.unsigned("FORMAT precision")
		field.Decimals = decimals.Value % 10
		return field, err
	default:
		if letter(field.Kind) {
			return field, p.unsupported(p.next, "FORMAT descriptor "+string(field.Kind))
		}
		return field, p.malformed(p.next, "expected a FORMAT field")
	}
}
