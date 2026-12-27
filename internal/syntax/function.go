package syntax

import (
	"fmt"
	"strings"

	"fortran1/internal/source"
)

// StatementFunction is a non-executable definition. Its body sees its own
// dummy slots and the program's current scalar storage.
type StatementFunction struct {
	Name       string
	Position   source.Position
	Parameters []*Variable
	Body       Expression
}

type Call struct {
	Name       string
	Position   source.Position
	Arguments  []Expression
	Definition *StatementFunction
	Routine    Routine
}

func (*Call) expression() {}

func (c *Call) Mode() Mode {
	if c.Name[0] == 'X' {
		return Fixed
	}
	return Floating
}

// Routine identifies the operation of an installed built-in or tape function.
// The argument mode and the initial X distinguish the mode variants.
type Routine uint8

const (
	Absolute Routine = iota + 1
	Truncate
	Remainder
	Largest
	Smallest
	Convert
	Sign
	SquareRoot
)

type signature struct {
	routine  Routine
	mode     Mode
	count    int
	variadic bool
}

var installedFunctions = map[string]signature{
	"ABSF":   {Absolute, Floating, 1, false},
	"XABSF":  {Absolute, Fixed, 1, false},
	"INTF":   {Truncate, Floating, 1, false},
	"XINTF":  {Truncate, Floating, 1, false},
	"MODF":   {Remainder, Floating, 2, false},
	"XMODF":  {Remainder, Fixed, 2, false},
	"MAX0F":  {Largest, Fixed, 2, true},
	"MAX1F":  {Largest, Floating, 2, true},
	"XMAX0F": {Largest, Fixed, 2, true},
	"XMAX1F": {Largest, Floating, 2, true},
	"MIN0F":  {Smallest, Fixed, 2, true},
	"MIN1F":  {Smallest, Floating, 2, true},
	"XMIN0F": {Smallest, Fixed, 2, true},
	"XMIN1F": {Smallest, Floating, 2, true},
	"FLOATF": {Convert, Fixed, 1, false},
	"XFIXF":  {Truncate, Floating, 1, false},
	"SIGNF":  {Sign, Floating, 2, false},
	"XSIGNF": {Sign, Fixed, 2, false},

	"SQRTF": {SquareRoot, Floating, 1, false},
}

func shippedTapeFunction(name string) bool {
	switch name {
	case "SINF", "COSF", "EXPF", "ATANF", "LOGF", "SQRTF", "TANHF":
		return true
	default:
		return false
	}
}

func (p *parser) functionAhead() bool {
	end := p.nameEnd()
	return p.char(end) == '(' && functionLike(p.Text[p.next:end])
}

func (p *parser) functionName() (string, error) {
	start, end := p.next, p.nameEnd()
	if end-start > 7 {
		return "", p.malformed(start+7, "function name exceeds seven characters")
	}
	// The caller has identified the name and its opening parenthesis.
	p.next = end + 1
	return p.Text[start:end], nil
}

func (p *parser) functionCall() (*Call, error) {
	at := p.position(p.next)
	name, err := p.functionName()
	if err != nil {
		return nil, err
	}
	call := &Call{Name: name, Position: at}
	if p.take(")") {
		return call, nil // binding reports arity using the resolved signature
	}
	for {
		arg, err := p.sum()
		if err != nil {
			return nil, err
		}
		call.Arguments = append(call.Arguments, arg)
		if p.take(")") {
			return call, nil
		}
		if !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' or ')' after function argument")
		}
	}
}

func (p *parser) statementFunction() (*StatementFunction, error) {
	at := p.position(p.next)
	name, err := p.functionName()
	if err != nil {
		return nil, err
	}
	def := &StatementFunction{Name: name, Position: at}
	for {
		dummy, err := p.variable()
		if err != nil {
			return nil, err
		}
		def.Parameters = append(def.Parameters, dummy)
		if p.take(")=") {
			break
		}
		if !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' or ')' after statement function dummy")
		}
	}
	def.Body, err = p.sum()
	return def, err
}

type functionBindings struct {
	declared map[string]bool
	defined  map[string]*StatementFunction
	stems    map[string]source.Position
	vars     map[string]source.Position
	dummies  map[string]int // non-nil only while binding a definition
}

func (s *symbolTable) bindFunction(def *StatementFunction) error {
	if _, builtIn := installedFunctions[def.Name]; builtIn || shippedTapeFunction(def.Name) {
		return invalid(def.Position, "statement function %s conflicts with a system function", def.Name)
	}
	if first := s.functions.defined[def.Name]; first != nil {
		return invalid(def.Position, "duplicate statement function %s (first defined at %s)", def.Name, first.Position)
	}
	if err := s.functions.useName(def.Position, def.Name); err != nil {
		return err
	}
	dummies := make(map[string]int, len(def.Parameters))
	for i, dummy := range def.Parameters {
		if _, exists := dummies[dummy.Name]; exists {
			return invalid(dummy.Position, "duplicate dummy %s in statement function %s", dummy.Name, def.Name)
		}
		dummies[dummy.Name] = i
	}
	s.functions.dummies = dummies
	err := s.expression(def.Body)
	s.functions.dummies = nil
	if err != nil {
		return err
	}
	s.functions.defined[def.Name] = def
	return nil
}

func (s *symbolTable) bindCall(call *Call) error {
	if spec, ok := installedFunctions[call.Name]; ok {
		if err := checkArity(call, spec.count, spec.variadic); err != nil {
			return err
		}
		call.Routine = spec.routine
		return s.bindArguments(call, func(_ int) Mode { return spec.mode })
	}
	if def := s.functions.defined[call.Name]; def != nil {
		if err := checkArity(call, len(def.Parameters), false); err != nil {
			return err
		}
		call.Definition = def
		return s.bindArguments(call, func(i int) Mode { return def.Parameters[i].Mode() })
	}
	if s.functions.declared[call.Name] {
		return invalid(call.Position, "statement function %s must be defined before use in a definition", call.Name)
	}
	return &source.Diagnostic{
		Position: call.Position, Kind: source.Unsupported,
		Message: fmt.Sprintf("function %s is unavailable in this interpreter", call.Name),
	}
}

func (s *symbolTable) bindArguments(call *Call, modeAt func(int) Mode) error {
	if err := s.functions.useName(call.Position, call.Name); err != nil {
		return err
	}
	for i, arg := range call.Arguments {
		if err := s.expression(arg); err != nil {
			return err
		}
		if want := modeAt(i); arg.Mode() != want {
			mode := "fixed-point"
			if want == Floating {
				mode = "floating-point"
			}
			return invalid(call.Position, "argument %d of %s must be %s", i+1, call.Name, mode)
		}
	}
	return nil
}

func checkArity(call *Call, count int, variadic bool) error {
	if variadic && len(call.Arguments) < count {
		return invalid(call.Position, "%s requires at least %d arguments, got %d", call.Name, count, len(call.Arguments))
	}
	if !variadic && len(call.Arguments) != count {
		noun := "arguments"
		if count == 1 {
			noun = "argument"
		}
		return invalid(call.Position, "%s requires %d %s, got %d", call.Name, count, noun, len(call.Arguments))
	}
	return nil
}

func (f *functionBindings) useName(at source.Position, name string) error {
	stem := strings.TrimSuffix(name, "F")
	if pos, exists := f.vars[stem]; exists {
		return invalid(at, "function %s conflicts with variable %s at %s", name, stem, pos)
	}
	if _, exists := f.stems[stem]; !exists {
		f.stems[stem] = at
	}
	return nil
}

func (s *symbolTable) useVariable(v *Variable) error {
	if pos, exists := s.functions.stems[v.Name]; exists {
		return invalid(v.Position, "variable %s conflicts with function %sF at %s", v.Name, v.Name, pos)
	}
	if _, exists := s.functions.vars[v.Name]; !exists {
		s.functions.vars[v.Name] = v.Position
	}
	return nil
}
