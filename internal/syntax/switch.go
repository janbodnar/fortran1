package syntax

import "fortran1/internal/source"

// frequency is one entry of a FREQUENCY statement. The estimates helped the
// IBM compiler to assign index registers. They are checked and then dropped.
type frequency struct {
	label source.Label
	count int
}

func (p *parser) computedGoTo() (*ComputedGoTo, error) {
	targets, err := p.branchList()
	if err != nil {
		return nil, err
	}
	if !p.take(",") {
		return nil, p.malformed(p.next, "expected ',' before the computed GO TO variable")
	}
	index, err := p.variable()
	return &ComputedGoTo{Targets: targets, Index: index}, err
}

func (p *parser) assignedGoTo() (*AssignedGoTo, error) {
	variable, err := p.variable()
	if err != nil {
		return nil, err
	}
	if !p.take(",(") {
		return nil, p.malformed(p.next, "expected ',(' before the assigned GO TO labels")
	}
	targets, err := p.branchList()
	return &AssignedGoTo{Variable: variable, Targets: targets}, err
}

// branchList reads labels up to and including the closing parenthesis.
func (p *parser) branchList() ([]Branch, error) {
	var targets []Branch
	for {
		label, err := p.labelReference()
		if err != nil {
			return nil, err
		}
		targets = append(targets, Branch{Label: label})
		if p.take(")") {
			return targets, nil
		}
		if !p.take(",") {
			return nil, p.malformed(p.next, "expected ',' or ')' in GO TO labels")
		}
	}
}

func (p *parser) assign() (*Assign, error) {
	label, err := p.labelReference()
	if err != nil {
		return nil, err
	}
	if !p.take("TO") {
		return nil, p.malformed(p.next, "expected TO after the ASSIGN label")
	}
	target, err := p.variable()
	return &Assign{Label: label, Target: target}, err
}

func (p *parser) frequency() ([]frequency, error) {
	var entries []frequency
	for {
		label, err := p.labelReference()
		if err != nil {
			return nil, err
		}
		if !p.take("(") {
			return nil, p.malformed(p.next, "expected '(' after the FREQUENCY label")
		}
		entry := frequency{label: label}
		for {
			if _, err := p.unsigned("frequency estimate"); err != nil {
				return nil, err
			}
			entry.count++
			if !p.take(",") {
				break
			}
		}
		if !p.take(")") {
			return nil, p.malformed(p.next, "expected ')' after frequency estimates")
		}
		entries = append(entries, entry)
		if !p.take(",") {
			return entries, nil
		}
	}
}

// switchVariable binds the unsubscripted fixed-point variable of ASSIGN and
// of the computed and assigned GO TO.
func (s *symbolTable) switchVariable(v *Variable, statement string) error {
	if v.Mode() != Fixed {
		return invalid(v.Position, "%s variable %s must be fixed-point", statement, v.Name)
	}
	return s.variable(v)
}

func bindAssign(s *symbolTable, op *Assign, active *Loop, destinations map[int]int, labels map[int]source.Position) error {
	if err := s.switchVariable(op.Target, "ASSIGN"); err != nil {
		return err
	}
	if err := checkDOControlWrite(active, op.Target, "ASSIGN redefines"); err != nil {
		return err
	}
	_, err := executableLabel(op.Label, "ASSIGN", destinations, labels)
	return err
}

func executableLabel(ref source.Label, use string, destinations map[int]int, labels map[int]source.Position) (int, error) {
	pc, ok := destinations[ref.Value]
	if ok {
		return pc, nil
	}
	if _, exists := labels[ref.Value]; exists {
		return 0, invalid(ref.Position, "%s label %d must identify an executable statement", use, ref.Value)
	}
	return 0, invalid(ref.Position, "undefined %s label %d", use, ref.Value)
}

// checkAssignedRange applies addendum VI. When an assigned GO TO lies in a DO
// nest, its targets inside that nest must share one exclusive range.
func checkAssignedRange(program *Program, from int, op *AssignedGoTo) error {
	root := program.Instructions[from].Range.Root()
	if root == nil {
		return nil
	}
	var shared *Loop
	for _, target := range op.Targets {
		if !root.Contains(target.PC) {
			continue
		}
		loop := program.Instructions[target.PC].Range
		if shared != nil && loop != shared {
			return invalid(target.Label.Position,
				"assigned GO TO labels within a DO nest must lie in the exclusive range of a single DO")
		}
		shared = loop
	}
	return nil
}

// bindFrequencies checks the statement types and estimate counts in the
// manual's table (PDF page 40) as amended by addendum XI.
func bindFrequencies(entries []frequency, program *Program, destinations map[int]int, labels map[int]source.Position) error {
	for _, entry := range entries {
		pc, err := executableLabel(entry.label, "FREQUENCY", destinations, labels)
		if err != nil {
			return err
		}
		want := 0
		switch op := program.Instructions[pc].Op.(type) {
		case *ComputedGoTo:
			want = len(op.Targets)
		case *ArithmeticIf:
			want = len(op.Targets)
		case *SenseSwitchIf:
			want = len(op.Targets)
		case *TriggerIf:
			want = len(op.Targets)
		case *Loop:
			want = 1
		}
		at, label := entry.label.Position, entry.label.Value
		switch {
		case want == 0:
			return invalid(at, "statement %d takes no estimates in FREQUENCY", label)
		case want == 1 && entry.count != 1:
			return invalid(at, "statement %d needs 1 estimate, got %d", label, entry.count)
		case want != entry.count:
			return invalid(at, "statement %d needs %d estimates, got %d", label, want, entry.count)
		}
	}
	return nil
}
