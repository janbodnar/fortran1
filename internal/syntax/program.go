// Package syntax parses and binds the initial fixed-point FORTRAN I subset.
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
	expression()
}

type Literal struct {
	Position source.Position
	Value    int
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

func (Literal) expression()   {}
func (*Variable) expression() {}
func (Unary) expression()     {}
func (Binary) expression()    {}

// Non-executable cards retain their position for declaration ordering and
// DO range validation.
type statement struct {
	Instruction
	format     *IntegerFormat
	dimensions []dimension
}
