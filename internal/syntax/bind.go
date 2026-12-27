package syntax

import (
	"fmt"
	"slices"

	"fortran1/internal/source"
)

func bind(statements []statement) (*Program, error) {
	program := &Program{Formats: make(map[int]IntegerFormat)}
	labels := make(map[int]source.Position)
	destinations := make(map[int]int)
	for _, stmt := range statements {
		if label := stmt.Label; label != nil {
			if first, exists := labels[label.Value]; exists {
				return nil, invalid(label.Position, "duplicate label %d (first defined at %s)", label.Value, first)
			}
			labels[label.Value] = label.Position
			if stmt.format != nil {
				program.Formats[label.Value] = *stmt.format
			} else {
				destinations[label.Value] = len(program.Instructions)
			}
		}
		if stmt.format == nil {
			program.Instructions = append(program.Instructions, stmt.Instruction)
		}
	}

	symbols := symbolTable{slots: make(map[string]int)}
	var active *Loop
	pc := -1
	for i, stmt := range statements {
		if stmt.format != nil {
			continue
		}
		pc++
		for active != nil && pc > active.End {
			active = active.Parent
		}
		program.Instructions[pc].Range = active
		switch op := stmt.Op.(type) {
		case *Assignment:
			if err := symbols.variable(op.Target); err != nil {
				return nil, err
			}
			if err := checkDOControlWrite(active, op.Target, "assignment to"); err != nil {
				return nil, err
			}
			if err := symbols.expression(op.Value); err != nil {
				return nil, err
			}
		case *Print:
			if _, exists := program.Formats[op.Format.Value]; !exists {
				if _, exists := labels[op.Format.Value]; exists {
					return nil, invalid(op.Format.Position, "label %d is not a FORMAT statement", op.Format.Value)
				}
				return nil, invalid(op.Format.Position, "undefined FORMAT label %d", op.Format.Value)
			}
			if err := symbols.variable(op.Value); err != nil {
				return nil, err
			}
		case *Loop:
			if err := symbols.variable(op.Index); err != nil {
				return nil, err
			}
			if err := checkDOControlWrite(active, op.Index, "DO redefines"); err != nil {
				return nil, err
			}
			for _, operand := range op.parameters() {
				if err := symbols.expression(operand); err != nil {
					return nil, err
				}
			}
			if err := resolveLoop(op, pc, program, destinations); err != nil {
				return nil, err
			}
			if statements[i+1].format != nil {
				return nil, invalid(statements[i+1].Position, "the first statement in a DO range must be executable")
			}
			if active != nil && op.End > active.End {
				return nil, invalid(stmt.Position, "DO ranges may not cross")
			}
			op.Parent = active
			root := op.Root()
			root.ControlSlots = addSlot(root.ControlSlots, op.Index)
			for _, operand := range op.parameters() {
				if v, ok := operand.(*Variable); ok {
					root.ControlSlots = addSlot(root.ControlSlots, v)
				}
			}
			active = op
		case *ArithmeticIf:
			if err := symbols.expression(op.Value); err != nil {
				return nil, err
			}
		}
	}

	if len(program.Instructions) == 0 {
		var at source.Position
		if len(statements) != 0 {
			at = statements[0].Position
		}
		return nil, invalid(at, "program requires an executable statement")
	}
	last := program.Instructions[len(program.Instructions)-1]
	switch last.Op.(type) {
	case Stop, *GoTo, *ArithmeticIf:
	default:
		return nil, invalid(last.Position, "last executable statement must be STOP, GO TO, or arithmetic IF")
	}
	if err := bindTransfers(program, destinations); err != nil {
		return nil, err
	}
	program.Symbols = symbols.names
	return program, nil
}

func resolveLoop(loop *Loop, pc int, program *Program, destinations map[int]int) error {
	first, firstConstant := loop.First.(Literal)
	last, lastConstant := loop.Last.(Literal)
	if firstConstant && first.Value == 0 {
		return invalid(first.Position, "DO start must be positive")
	}
	if lastConstant && (last.Value == 0 || firstConstant && last.Value < first.Value) {
		return invalid(last.Position, "DO limit must be positive and at least its start")
	}
	if step, ok := loop.Increment.(Literal); ok && step.Value == 0 {
		return invalid(step.Position, "DO increment must be positive")
	}
	ref := loop.Terminal
	end, exists := destinations[ref.Value]
	if !exists {
		if _, exists := program.Formats[ref.Value]; exists {
			return invalid(ref.Position, "DO terminal label %d must identify an executable statement", ref.Value)
		}
		return invalid(ref.Position, "undefined DO terminal label %d", ref.Value)
	}
	if end <= pc {
		return invalid(ref.Position, "DO terminal label %d must follow the DO", ref.Value)
	}
	if _, ok := program.Instructions[end].Op.(*Loop); ok {
		return invalid(ref.Position, "DO terminal cannot be a DO statement")
	}
	loop.Header = pc
	loop.End = end
	return nil
}

func addSlot(slots []int, v *Variable) []int {
	if slices.Contains(slots, v.Slot) {
		return slots
	}
	return append(slots, v.Slot)
}

func checkDOControlWrite(active *Loop, v *Variable, action string) error {
	for loop := active; loop != nil; loop = loop.Parent {
		if loop.Index.Slot == v.Slot {
			return invalid(v.Position, "%s active DO index %s", action, v.Name)
		}
		for _, operand := range loop.parameters() {
			if parameter, ok := operand.(*Variable); ok && parameter.Slot == v.Slot {
				return invalid(v.Position, "%s active DO parameter %s", action, v.Name)
			}
		}
	}
	return nil
}

type symbolTable struct {
	slots map[string]int
	names []string
}

func (s *symbolTable) variable(v *Variable) error {
	if initial := v.Name[0]; initial < 'I' || initial > 'N' {
		return unavailable(v.Position, "floating-point variable "+v.Name)
	}
	slot, exists := s.slots[v.Name]
	if !exists {
		slot = len(s.names)
		s.slots[v.Name] = slot
		s.names = append(s.names, v.Name)
	}
	v.Slot = slot
	return nil
}

func (s *symbolTable) expression(value Expression) error {
	switch value := value.(type) {
	case *Variable:
		return s.variable(value)
	case Unary:
		return s.expression(value.Operand)
	case Binary:
		if err := s.expression(value.Left); err != nil {
			return err
		}
		return s.expression(value.Right)
	}
	return nil
}

func invalid(at source.Position, format string, args ...any) error {
	return &source.Diagnostic{Position: at, Kind: source.MalformedSource, Message: fmt.Sprintf(format, args...)}
}

func unavailable(at source.Position, feature string) error {
	return &source.Diagnostic{Position: at, Kind: source.Unsupported, Message: feature + " outside the initial subset"}
}
