package interpreter

import "fortran1/internal/syntax"

// A format cursor walks the fields without expanding repetition groups.
// In a reversion, only the outer frame starts at a different index.
type formatCursor struct {
	outer, inner fieldCursor
}

type fieldCursor struct {
	fields []syntax.Field
	index  int
	done   int
}

func (c *fieldCursor) next() *syntax.Field {
	if c.index == len(c.fields) {
		return nil
	}
	field := &c.fields[c.index]
	c.done++
	if c.done == field.Repeat {
		c.index++
		c.done = 0
	}
	return field
}

func (c *formatCursor) next() *syntax.Field {
	for {
		if field := c.inner.next(); field != nil {
			return field
		}
		field := c.outer.next()
		if field == nil || field.Kind != '(' {
			return field
		}
		c.inner = fieldCursor{fields: field.Group}
	}
}

func hasNumericField(fields []syntax.Field) bool {
	for _, field := range fields {
		if field.Numeric() || hasNumericField(field.Group) {
			return true
		}
	}
	return false
}
