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
	case hasEquals && parenthesizedTarget(lhs) && p.functionAhead():
		stmt.function, err = p.statementFunction()
	case hasEquals && (isName(lhs) || parenthesizedTarget(lhs)):
		stmt.Op, err = p.assignment()
	case p.take("DIMENSION"):
		stmt.dimensions, err = p.dimension()
	case p.take("FORMAT("):
		if p.Label == nil {
			return stmt, p.malformed(0, "FORMAT requires a statement label")
		}
		stmt.format, err = p.formatSpec()
	case p.take("EQUIVALENCE"):
		stmt.shared, err = p.equivalence()
	case p.take("FREQUENCY"):
		stmt.frequencies, err = p.frequency()
	case p.take("ASSIGN"):
		stmt.Op, err = p.assign()
	case p.take("PRINT"):
		stmt.Op, err = p.formattedIO(Printer)
	case p.take("PUNCH"):
		stmt.Op, err = p.formattedIO(CardPunch)
	case p.take("READINPUTTAPE"):
		stmt.Op, err = p.formattedIO(InputTape)
	case p.take("WRITEOUTPUTTAPE"):
		stmt.Op, err = p.formattedIO(OutputTape)
	case p.take("ENDFILE"):
		stmt.Op, err = p.tapeControl(EndFile)
	case p.take("REWIND"):
		stmt.Op, err = p.tapeControl(Rewind)
	case p.take("BACKSPACE"):
		stmt.Op, err = p.tapeControl(Backspace)
	case strings.HasPrefix(p.Text, "READTAPE"), strings.HasPrefix(p.Text, "READDRUM"):
		return stmt, p.unsupported(0, deferredStatement(p.Text)+" statement")
	case p.take("READ"):
		stmt.Op, err = p.formattedIO(CardReader)
	case p.take("GOTO"):
		stmt.Op, err = p.goTo()
	case p.take("SENSELIGHT"):
		var light int
		light, err = p.numberBetween("SENSE LIGHT number", 0, 4)
		stmt.Op = SenseLight{Number: light}
	case p.take("IF(SENSELIGHT"):
		stmt.Op, err = p.senseLightIf()
	case p.take("IF(SENSESWITCH"):
		stmt.Op, err = p.senseSwitchIf()
	case p.take("IFACCUMULATOROVERFLOW"):
		stmt.Op, err = p.triggerIf(AccumulatorOverflow)
	case p.take("IFQUOTIENTOVERFLOW"):
		stmt.Op, err = p.triggerIf(QuotientOverflow)
	case p.take("IFDIVIDECHECK"):
		stmt.Op, err = p.triggerIf(DivideCheck)
	case p.take("IF("):
		stmt.Op, err = p.arithmeticIf()
	case p.Text == "CONTINUE":
		p.next = len(p.Text)
		stmt.Op = Continue{}
	case p.Text == "STOP":
		p.next = len(p.Text)
		stmt.Op = Stop{Position: p.position(0)}
	case p.Text == "PAUSE", numbered(p.Text, "PAUSE"):
		p.next = len("PAUSE")
		pause := Pause{Position: p.position(0)}
		pause.Number, err = p.octal("PAUSE number")
		stmt.Op = pause
	case numbered(p.Text, "STOP"):
		p.next = len("STOP")
		stop := Stop{Position: p.position(0), Numbered: true}
		stop.Number, err = p.octal("STOP number")
		stmt.Op = stop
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

// numbered reports whether digits follow the keyword STOP or PAUSE.
func numbered(text, keyword string) bool {
	operand, ok := strings.CutPrefix(text, keyword)
	return ok && operand != "" && strings.Trim(operand, "0123456789") == ""
}

func deferredStatement(text string) string {
	for _, name := range []string{
		"READTAPE", "READDRUM", "WRITETAPE", "WRITEDRUM",
	} {
		if strings.HasPrefix(text, name) {
			return name
		}
	}
	return ""
}

func (p *parser) assignment() (*Assignment, error) {
	target, err := p.reference()
	if err != nil {
		return nil, err
	}
	// Statement classification has already established the equals sign.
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
	loop, err := p.loopBounds()
	if err != nil {
		return nil, err
	}
	loop.Terminal = terminal
	return loop, nil
}

func (p *parser) loopBounds() (*Loop, error) {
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
	return &Loop{Index: index, First: first, Last: last, Increment: increment}, nil
}

func (p *parser) bound() (Expression, error) {
	if letter(p.peek()) {
		return p.variable()
	}
	return p.unsigned("DO bound")
}

func (p *parser) goTo() (Operation, error) {
	switch {
	case p.take("("):
		return p.computedGoTo()
	case letter(p.peek()):
		return p.assignedGoTo()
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
	return stmt, p.ifLabels(stmt.Targets[:])
}

func (p *parser) triggerIf(trigger Trigger) (*TriggerIf, error) {
	op := &TriggerIf{Trigger: trigger}
	return op, p.ifLabels(op.Targets[:])
}

// ifLabels reads one label for each outcome of an IF-type statement.
func (p *parser) ifLabels(targets []Branch) error {
	for i := range targets {
		if i > 0 && !p.take(",") {
			return p.malformed(p.next, "expected ',' between IF labels")
		}
		label, err := p.labelReference()
		if err != nil {
			return err
		}
		targets[i] = Branch{Label: label}
	}
	return nil
}

// octal reads the number that STOP or PAUSE shows in the 15-bit address
// field. No digits give 0.
func (p *parser) octal(description string) (int, error) {
	start, value := p.next, 0
	for ; digit(p.peek()); p.next++ {
		if p.next-start == 5 {
			return 0, p.malformed(p.next, description+" exceeds five digits")
		}
		if p.peek() > '7' {
			return 0, p.malformed(p.next, "expected an octal digit in "+description)
		}
		value = value*8 + int(p.peek()-'0')
	}
	return value, nil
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
	p.next = p.nameEnd()
	if p.next-start > 6 {
		return nil, p.malformed(start+6, "variable name exceeds six characters")
	}
	return &Variable{Position: p.position(start), Name: p.Text[start:p.next]}, nil
}

func (p *parser) nameEnd() int {
	end := p.next
	for letter(p.char(end)) || digit(p.char(end)) {
		end++
	}
	return end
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
