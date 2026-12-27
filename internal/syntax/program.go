// Package syntax parses and binds the supported FORTRAN I forms.
package syntax

import "fortran1/internal/source"

// Program is ready for execution. Scalar slots index Symbols and DO
// terminals index Instructions. FORMAT labels index the separate Formats table.
type Program struct {
	Instructions []Instruction
	Formats      map[int]IntegerFormat
	Symbols      []string
	Arrays       []*Array
	ArrayCells   int
	boundaries   []int
}

type Instruction struct {
	Position source.Position
	Label    *source.Label
	Op       Operation
	Range    *Loop
}

type Operation interface {
	operation()
}

type Assignment struct {
	Target *Variable
	Value  Expression
}

type Loop struct {
	Terminal     source.Label
	Index        *Variable
	First        Expression
	Last         Expression
	Increment    Expression
	Header       int
	End          int
	Parent       *Loop
	ControlSlots []int // populated on the outermost DO for the whole nest
}

type Branch struct {
	Label source.Label
	PC    int
}

type GoTo struct{ Target Branch }

type ArithmeticIf struct {
	Value   Expression
	Targets [3]Branch // negative, zero, positive
}

type Print struct {
	Format source.Label
	Value  *Variable
}

type Continue struct{}
type Stop struct{}

func (*Assignment) operation()   {}
func (*Loop) operation()         {}
func (*GoTo) operation()         {}
func (*ArithmeticIf) operation() {}
func (*Print) operation()        {}
func (Continue) operation()      {}
func (Stop) operation()          {}

type IntegerFormat struct {
	Position      source.Position
	WidthPosition source.Position
	Width         int
}

type Expression interface {
	Mode() Mode
	expression()
}

type Mode uint8

const (
	Fixed Mode = iota
	Floating
)

type Literal struct {
	Position source.Position
	Value    int
}

type FloatLiteral struct {
	Position source.Position
	Value    float64
}

type Variable struct {
	Position   source.Position
	Name       string
	Slot       int // scalar slot
	Array      *Array
	Subscripts []Subscript
}

type Unary struct {
	Position source.Position
	Operator byte
	Operand  Expression
}

type Binary struct {
	Position source.Position
	Operator byte
	Left     Expression
	Right    Expression
}

type Power struct {
	Position source.Position
	Base     Expression
	Exponent Expression
}

func (Literal) expression()      {}
func (FloatLiteral) expression() {}
func (*Variable) expression()    {}
func (Unary) expression()        {}
func (Binary) expression()       {}
func (Power) expression()        {}

func (Literal) Mode() Mode      { return Fixed }
func (FloatLiteral) Mode() Mode { return Floating }
func (u Unary) Mode() Mode      { return u.Operand.Mode() }
func (b Binary) Mode() Mode     { return b.Left.Mode() }
func (p Power) Mode() Mode      { return p.Base.Mode() }

func (v *Variable) Mode() Mode {
	if v.Name[0] >= 'I' && v.Name[0] <= 'N' {
		return Fixed
	}
	return Floating
}

// Non-executable cards retain their position for declaration ordering and
// DO range validation.
type statement struct {
	Instruction
	format     *IntegerFormat
	dimensions []dimension
}
