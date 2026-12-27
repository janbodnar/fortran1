package syntax

import "fortran1/internal/source"

func (loop *Loop) parameters() [3]Expression {
	return [3]Expression{loop.First, loop.Last, loop.Increment}
}

func (loop *Loop) Root() *Loop {
	for loop != nil && loop.Parent != nil {
		loop = loop.Parent
	}
	return loop
}

// Contains reports whether pc is in the DO range. The header starts the DO
// but is outside its own range.
func (loop *Loop) Contains(pc int) bool {
	return loop != nil && pc > loop.Header && pc <= loop.End
}

// SameDOPart applies addendum V. A DO or terminal strictly between the two
// points prevents re-entry. A terminal can itself be the return point.
func (p *Program) SameDOPart(from, to int) bool {
	if p.Instructions[from].Range != p.Instructions[to].Range {
		return false
	}
	lo, hi := min(from, to), max(from, to)
	return lo == hi || p.boundaries[lo+1] == p.boundaries[hi]
}

type transferEdge struct {
	from   int
	target *Branch
}

func bindTransfers(program *Program, destinations map[int]int, labels map[int]source.Position) error {
	var edges []transferEdge
	boundary := make([]bool, len(program.Instructions))
	for pc, instruction := range program.Instructions {
		switch op := instruction.Op.(type) {
		case *GoTo:
			edges = append(edges, transferEdge{from: pc, target: &op.Target})
		case *ArithmeticIf:
			for i := range op.Targets {
				edges = append(edges, transferEdge{from: pc, target: &op.Targets[i]})
			}
		case *Loop:
			boundary[pc], boundary[op.End] = true, true
		}
	}
	program.boundaries = make([]int, len(boundary)+1)
	for pc, marked := range boundary {
		program.boundaries[pc+1] = program.boundaries[pc]
		if marked {
			program.boundaries[pc+1]++
		}
	}

	exits := make(map[*Loop][]int)
	for _, edge := range edges {
		ref := edge.target.Label
		to, ok := destinations[ref.Value]
		if !ok {
			if _, exists := labels[ref.Value]; exists {
				return invalid(ref.Position, "branch label %d must identify an executable statement", ref.Value)
			}
			return invalid(ref.Position, "undefined branch label %d", ref.Value)
		}
		edge.target.PC = to
		if root := program.Instructions[edge.from].Range.Root(); root != nil && !root.Contains(to) && to != root.Header {
			exits[root] = append(exits[root], edge.from)
		}
	}
	for _, edge := range edges {
		to := edge.target.PC
		rangeAtTarget := program.Instructions[to].Range
		if rangeAtTarget == nil || rangeAtTarget.Contains(edge.from) {
			continue
		}
		root := rangeAtTarget.Root()
		if !root.Contains(edge.from) && edge.from != root.Header && possibleReturn(program, exits[root], to) {
			continue
		}
		return invalid(edge.target.Label.Position, "illegal transfer into DO range at label %d", edge.target.Label.Value)
	}
	return nil
}

func possibleReturn(program *Program, exits []int, to int) bool {
	for _, from := range exits {
		if program.SameDOPart(from, to) {
			return true
		}
	}
	return false
}
