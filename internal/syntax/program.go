// Package syntax parses and binds the supported FORTRAN I forms.
package syntax

import "fortran1/internal/source"

// Program is ready for execution. Scalar slots index Symbols and Addresses.
// Addresses and array bases count the cells of one common store. DO
// terminals index Instructions. FORMAT labels index the separate Formats table.
type Program struct {
	Instructions []Instruction
	Formats      map[int]*Format
	Symbols      []string
	Addresses    []int
	Arrays       []*Array
	Cells        int
	Tested       Trigger         // triggers that any IF of the deck tests
	Punch        source.Position // first PUNCH, zero without one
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

// transferOperation is an IF-type or GO TO-type statement. DO sequencing does
// not follow it, and it may be the last executable statement.
type transferOperation interface {
	Operation
	branches() []*Branch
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

// ComputedGoTo selects Targets[i-1] for the value i of Index.
type ComputedGoTo struct {
	Targets []Branch
	Index   *Variable
}

// AssignedGoTo goes to the label that ASSIGN last stored in Variable. The
// label must be one of Targets.
type AssignedGoTo struct {
	Variable *Variable
	Targets  []Branch
}

type Assign struct {
	Label  source.Label
	Target *Variable
}

type FormattedIO struct {
	Device Device
	Unit   Expression // tape unit, nil for the other devices
	Format source.Label
	Items  []IOItem
}

// WordIO transfers machine words without a FORMAT.
type WordIO struct {
	Device   Device
	Unit     Expression // tape unit or drum number
	Location Expression // first drum location, nil for a tape
	Items    []IOItem   // empty if READ TAPE skips a record
}

type Continue struct{}

// Stop holds the octal number shown on the 704 console. A bare STOP has none.
type Stop struct {
	Position source.Position
	Number   int
	Numbered bool
}

// Pause shows its octal number on the console and lets the program continue.
type Pause struct {
	Position source.Position
	Number   int
}

// SenseLight turns one light on, or all four off when Number is 0.
type SenseLight struct{ Number int }

// SenseLightIf also turns the tested light off.
type SenseLightIf struct {
	Number  int
	Targets [2]Branch // on, off
}

type SenseSwitchIf struct {
	Number  int
	Targets [2]Branch // down, up
}

// Trigger is a set of the 704's overflow and divide check indicators.
type Trigger uint8

const (
	AccumulatorOverflow Trigger = 1 << iota
	QuotientOverflow
	DivideCheck
)

// TriggerIf also turns the tested trigger off.
type TriggerIf struct {
	Trigger Trigger
	Targets [2]Branch // on, off
}

func (*Assignment) operation()    {}
func (*Loop) operation()          {}
func (*GoTo) operation()          {}
func (*ArithmeticIf) operation()  {}
func (*ComputedGoTo) operation()  {}
func (*AssignedGoTo) operation()  {}
func (*Assign) operation()        {}
func (*FormattedIO) operation()   {}
func (*WordIO) operation()        {}
func (Continue) operation()       {}
func (Stop) operation()           {}
func (Pause) operation()          {}
func (SenseLight) operation()     {}
func (*SenseLightIf) operation()  {}
func (*SenseSwitchIf) operation() {}
func (*TriggerIf) operation()     {}

func (op *GoTo) branches() []*Branch         { return []*Branch{&op.Target} }
func (op *ArithmeticIf) branches() []*Branch { return branchPointers(op.Targets[:]) }
func (op *ComputedGoTo) branches() []*Branch { return branchPointers(op.Targets) }
func (op *AssignedGoTo) branches() []*Branch { return branchPointers(op.Targets) }

func (op *SenseLightIf) branches() []*Branch  { return branchPointers(op.Targets[:]) }
func (op *SenseSwitchIf) branches() []*Branch { return branchPointers(op.Targets[:]) }
func (op *TriggerIf) branches() []*Branch     { return branchPointers(op.Targets[:]) }

func branchPointers(targets []Branch) []*Branch {
	pointers := make([]*Branch, len(targets))
	for i := range targets {
		pointers[i] = &targets[i]
	}
	return pointers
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
	Slot       int // scalar or dummy argument slot
	Dummy      bool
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
	format      *Format
	dimensions  []dimension
	function    *StatementFunction
	frequencies []frequency
	shared      [][]location
}
