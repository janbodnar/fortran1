package syntax

import "fortran1/internal/float704"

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
	left, err := p.power()
	if err != nil {
		return nil, err
	}
	for p.peek() == '*' || p.peek() == '/' {
		at, op := p.position(p.next), p.peek()
		p.next++
		right, err := p.power()
		if err != nil {
			return nil, err
		}
		left = Binary{Position: at, Operator: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) power() (Expression, error) {
	base, err := p.factor()
	if err != nil || !p.take("**") {
		return base, err
	}
	at := p.position(p.next - 2)
	exponent, err := p.factor()
	if err != nil {
		return nil, err
	}
	if p.take("**") {
		return nil, p.malformed(p.next-2, "chained exponentiation requires parentheses")
	}
	return Power{Position: at, Base: base, Exponent: exponent}, nil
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
	case digit(c), c == '.' && digit(p.char(p.next+1)):
		return p.number()
	case letter(c):
		if p.functionAhead() {
			return p.functionCall()
		}
		return p.reference()
	default:
		return nil, p.malformed(p.next, "expected an unsigned integer, variable, or parenthesized expression")
	}
}

func (p *parser) number() (Expression, error) {
	start := p.next
	for digit(p.peek()) {
		p.next++
	}
	if !p.take(".") {
		if p.peek() == 'E' {
			return nil, p.malformed(start, "floating-point literal requires a decimal point")
		}
		p.next = start
		return p.unsigned("unsigned integer")
	}
	for digit(p.peek()) {
		p.next++
	}
	if p.take("E") {
		if p.peek() == '+' || p.peek() == '-' {
			p.next++
		}
		if !digit(p.peek()) {
			return nil, p.malformed(p.next, "expected decimal exponent digits")
		}
		for digit(p.peek()) {
			p.next++
		}
	}
	value, err := float704.ParseDecimal(p.Text[start:p.next])
	if err != nil {
		return nil, p.malformed(start, err.Error()+" in literal")
	}
	return FloatLiteral{Position: p.position(start), Value: value}, nil
}
