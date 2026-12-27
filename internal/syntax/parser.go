package syntax

import (
	"strconv"
	"strings"

	"fortran1/internal/source"
)

// Parse consumes the positioned statements from source.ReadDeck. It returns a
// complete program or a diagnostic, so a failed parse cannot reach execution.
func Parse(deck []source.Statement) (*Program, error) {
	statements := make([]statement, 0, len(deck))
	for _, card := range deck {
		p := parser{Statement: card}
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)
	}
	return bind(statements)
}

type parser struct {
	source.Statement
	next int
}

func (p *parser) parseStatement() (statement, error) {
	stmt := statement{Instruction: Instruction{Label: p.Label, Position: p.position(0)}}
	lhs, rhs, hasEquals := p.assignmentParts()
	var err error
	switch {
	case hasEquals && isLoop(lhs, rhs):
		p.next = len("DO")
		stmt.Op, err = p.loop()
	case hasEquals && isName(lhs):
		stmt.Op, err = p.assignment()
	case hasEquals && parenthesizedTarget(lhs):
		return stmt, p.unsupported(strings.IndexByte(lhs, '('), "subscripted assignment or statement function")
	case p.take("FORMAT("):
		if p.Label == nil {
			return stmt, p.malformed(0, "FORMAT requires a statement label")
		}
		stmt.format, err = p.integerFormat()
	case p.take("PRINT"):
		stmt.Op, err = p.print()
	case p.take("GOTO"):
		stmt.Op, err = p.goTo()
	case strings.HasPrefix(p.Text, "IF(SENSELIGHT"), strings.HasPrefix(p.Text, "IF(SENSESWITCH"):
		return stmt, p.unsupported(0, "console sense IF")
	case p.take("IF("):
		stmt.Op, err = p.arithmeticIf()
	case p.Text == "CONTINUE":
		p.next = len(p.Text)
		stmt.Op = Continue{}
	case p.Text == "STOP":
		p.next = len(p.Text)
		stmt.Op = Stop{}
	case numberedStop(p.Text):
		return stmt, p.unsupported(len("STOP"), "numbered STOP")
	default:
		if name := deferredStatement(p.Text); name != "" {
			return stmt, p.unsupported(0, name+" statement")
		}
		return stmt, p.malformed(0, "unrecognized statement")
	}
	if err != nil {
		return stmt, err
	}
	if p.next != len(p.Text) {
		return stmt, p.malformed(p.next, "unexpected text after statement")
	}
	return stmt, nil
}

func (p *parser) assignmentParts() (lhs, rhs string, found bool) {
	for _, token := range p.Tokens {
		if token.Kind == source.Punctuation && token.Text == "=" {
			return p.Text[:token.Offset], p.Text[token.Offset+1:], true
		}
	}
	return "", "", false
}

// A DO header shares the shape of an assignment to an ordinary variable.
// Only a comma at the outer level distinguishes its bound list.
func isLoop(lhs, rhs string) bool {
	if !strings.HasPrefix(lhs, "DO") || len(lhs) < 4 || !digit(lhs[2]) {
		return false
	}
	depth := 0
	for i := 0; i < len(rhs); i++ {
		switch rhs[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

func isName(text string) bool {
	if len(text) == 0 || !letter(text[0]) {
		return false
	}
	for i := 1; i < len(text); i++ {
		if !letter(text[i]) && !digit(text[i]) {
			return false
		}
	}
	return true
}

func parenthesizedTarget(lhs string) bool {
	open := strings.IndexByte(lhs, '(')
	if open < 0 || !isName(lhs[:open]) {
		return false
	}
	depth := 0
	for i := open; i < len(lhs); i++ {
		switch lhs[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i == len(lhs)-1
			}
		}
	}
	return false
}

func numberedStop(text string) bool {
	operand, ok := strings.CutPrefix(text, "STOP")
	return ok && operand != "" && strings.Trim(operand, "0123456789") == ""
}

func deferredStatement(text string) string {
	for _, name := range []string{
		"IF", "ASSIGN", "READINPUTTAPE", "READTAPE", "READDRUM", "READ",
		"WRITEOUTPUTTAPE", "WRITETAPE", "WRITEDRUM", "PUNCH", "ENDFILE", "REWIND",
		"BACKSPACE", "SENSELIGHT", "PAUSE", "DIMENSION", "EQUIVALENCE", "FREQUENCY",
	} {
		if strings.HasPrefix(text, name) {
			return name
		}
	}
	return ""
}

func (p *parser) assignment() (*Assignment, error) {
	target, err := p.variable()
	if err != nil {
		return nil, err
	}
	// The scalar assignment shape has already established the equals sign.
	p.next++
	value, err := p.sum()
	if err != nil {
		return nil, err
	}
	return &Assignment{Target: target, Value: value}, nil
}

func (p *parser) loop() (*Loop, error) {
	terminal, err := p.labelReference()
	if err != nil {
		return nil, err
	}
	index, err := p.variable()
	if err != nil {
		return nil, err
	}
	if !p.take("=") {
		return nil, p.malformed(p.next, "expected '=' after DO index")
	}
	first, err := p.bound()
	if err != nil {
		return nil, err
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' between DO bounds")
	}
	last, err := p.bound()
	if err != nil {
		return nil, err
	}
	var increment Expression = Literal{Position: p.position(0), Value: 1}
	if p.take(",") {
		increment, err = p.bound()
		if err != nil {
			return nil, err
		}
	}
	return &Loop{Terminal: terminal, Index: index, First: first, Last: last, Increment: increment}, nil
}

func (p *parser) bound() (Expression, error) {
	if letter(p.peek()) {
		return p.variable()
	}
	return p.unsigned("DO bound")
}

func (p *parser) goTo() (*GoTo, error) {
	switch {
	case p.peek() == '(':
		return nil, p.unsupported(p.next, "computed GO TO")
	case letter(p.peek()):
		return nil, p.unsupported(p.next, "assigned GO TO")
	}
	label, err := p.labelReference()
	return &GoTo{Target: Branch{Label: label}}, err
}

func (p *parser) arithmeticIf() (*ArithmeticIf, error) {
	value, err := p.sum()
	if err != nil {
		return nil, err
	}
	if !p.take(")") {
		return nil, p.malformed(p.next, "expected ')' after IF expression")
	}
	stmt := &ArithmeticIf{Value: value}
	for i := range stmt.Targets {
		if i > 0 && !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' between IF labels")
		}
		label, err := p.labelReference()
		if err != nil {
			return nil, err
		}
		stmt.Targets[i] = Branch{Label: label}
	}
	return stmt, nil
}

func (p *parser) print() (*Print, error) {
	format, err := p.labelReference()
	if err != nil {
		return nil, err
	}
	if p.peek() == 0 {
		return nil, p.unsupported(p.next, "PRINT without a variable")
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' before PRINT variable")
	}
	if p.peek() == '(' {
		return nil, p.unsupported(p.next, "implied DO in PRINT")
	}
	value, err := p.variable()
	if err != nil {
		return nil, err
	}
	switch p.peek() {
	case ',':
		return nil, p.unsupported(p.next, "PRINT with more than one variable")
	case '(':
		return nil, p.unsupported(p.next, "subscripted PRINT variable")
	}
	return &Print{Format: format, Value: value}, nil
}

func (p *parser) integerFormat() (*IntegerFormat, error) {
	if !p.take("I") {
		switch c := p.peek(); {
		case digit(c), c == 'E', c == 'F', c == '(', c == '+', c == '-', c == '/':
			return nil, p.unsupported(p.next, "FORMAT other than a single I field")
		default:
			return nil, p.malformed(p.next, "expected an I field in FORMAT")
		}
	}
	start := p.next
	width, err := p.unsigned("FORMAT width")
	if err != nil {
		return nil, err
	}
	if width.Value < 1 || width.Value > 120 {
		return nil, p.malformed(start, "FORMAT width must be from 1 through 120")
	}
	if !p.take(")") {
		if p.peek() == ',' || p.peek() == '/' {
			return nil, p.unsupported(p.next, "FORMAT with multiple fields or records")
		}
		return nil, p.malformed(p.next, "expected ')' after FORMAT width")
	}
	return &IntegerFormat{Position: p.position(0), WidthPosition: width.Position, Width: width.Value}, nil
}

func (p *parser) labelReference() (source.Label, error) {
	label, err := p.unsigned("label reference")
	return source.Label{Value: label.Value, Position: label.Position}, err
}

func (p *parser) variable() (*Variable, error) {
	start := p.next
	if !letter(p.peek()) {
		return nil, p.malformed(start, "expected a variable name")
	}
	for letter(p.peek()) || digit(p.peek()) {
		p.next++
	}
	if p.next-start > 6 {
		return nil, p.malformed(start+6, "variable name exceeds six characters")
	}
	return &Variable{Position: p.position(start), Name: p.Text[start:p.next]}, nil
}

func (p *parser) unsigned(description string) (Literal, error) {
	start := p.next
	for digit(p.peek()) {
		p.next++
	}
	if p.next == start {
		return Literal{}, p.malformed(start, "expected "+description)
	}
	if p.next-start > 5 {
		return Literal{}, p.malformed(start+5, description+" exceeds five digits")
	}
	value, _ := strconv.Atoi(p.Text[start:p.next])
	if value > 32767 {
		return Literal{}, p.malformed(start, description+" exceeds 32767")
	}
	return Literal{Position: p.position(start), Value: value}, nil
}

func (p *parser) peek() byte { return p.char(p.next) }

func (p *parser) char(offset int) byte {
	if offset == len(p.Text) {
		return 0
	}
	return p.Text[offset]
}

func (p *parser) take(text string) bool {
	if !strings.HasPrefix(p.Text[p.next:], text) {
		return false
	}
	p.next += len(text)
	return true
}

func (p *parser) position(offset int) source.Position {
	if offset < len(p.Positions) {
		return p.Positions[offset]
	}
	at := p.Positions[len(p.Positions)-1]
	at.Column++
	return at
}

func (p *parser) malformed(offset int, message string) error {
	return &source.Diagnostic{Position: p.position(offset), Kind: source.MalformedSource, Message: message}
}

func (p *parser) unsupported(offset int, feature string) error {
	return unavailable(p.position(offset), feature)
}

func digit(c byte) bool  { return c >= '0' && c <= '9' }
func letter(c byte) bool { return c >= 'A' && c <= 'Z' }
