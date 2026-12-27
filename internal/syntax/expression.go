package syntax

func (p *parser) sum() (Expression, error) {
	start := p.next
	sign := p.peek()
	if sign == '+' || sign == '-' {
		p.next++
	}
	left, err := p.term()
	if err != nil {
		return nil, err
	}
	if sign == '+' || sign == '-' {
		left = Unary{Position: p.position(start), Operator: sign, Operand: left}
	}
	for p.peek() == '+' || p.peek() == '-' {
		at, op := p.position(p.next), p.peek()
		p.next++
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		left = Binary{Position: at, Operator: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) term() (Expression, error) {
	left, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.peek() == '*' || p.peek() == '/' {
		at, op := p.position(p.next), p.peek()
		if p.take("**") {
			return nil, p.unsupported(p.next-2, "exponentiation")
		}
		p.next++
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		left = Binary{Position: at, Operator: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) factor() (Expression, error) {
	switch c := p.peek(); {
	case p.take("("):
		value, err := p.sum()
		if err != nil {
			return nil, err
		}
		if !p.take(")") {
			return nil, p.malformed(p.next, "expected ')' after expression")
		}
		return value, nil
	case digit(c):
		start := p.next
		// A decimal point distinguishes floating literals in the documented
		// grammar. Detect it before enforcing the fixed-point magnitude limit.
		for digit(p.peek()) {
			p.next++
		}
		if p.peek() == '.' {
			return nil, p.unsupported(start, "floating-point literal")
		}
		p.next = start
		return p.unsigned("unsigned integer")
	case letter(c):
		v, err := p.variable()
		if err != nil {
			return nil, err
		}
		if p.peek() == '(' {
			return nil, p.unsupported(p.next, "function call or array reference")
		}
		return v, nil
	case c == '.' && digit(p.char(p.next+1)):
		return nil, p.unsupported(p.next, "floating-point literal")
	default:
		return nil, p.malformed(p.next, "expected an unsigned integer, variable, or parenthesized expression")
	}
}
