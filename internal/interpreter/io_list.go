package interpreter

import "fortran1/internal/syntax"

// visitItem receives the address of one list item and the innermost DO, real
// or implied, that is active there.
type visitItem func(active *syntax.Loop, v *syntax.Variable, address int) error

func (s storage) walkIO(items []syntax.IOItem, active *syntax.Loop, visit visitItem) error {
	for _, item := range items {
		switch v := item.(type) {
		case *syntax.Variable:
			if err := s.walkVariable(v, active, visit); err != nil {
				return err
			}
		case *syntax.ImpliedDO:
			first, frame, err := s.doFrame(v.Bounds)
			if err != nil {
				return err
			}
			index := s.scalar(v.Bounds.Index)
			for i := first; i <= frame.last; i += frame.step {
				index.store(syntax.Fixed, float64(i))
				if err := s.walkIO(v.Items, v.Bounds, visit); err != nil {
					return err
				}
			}
			index.clear()
		}
	}
	return nil
}

func (s storage) walkVariable(v *syntax.Variable, active *syntax.Loop, visit visitItem) error {
	if v.Array != nil && len(v.Subscripts) == 0 {
		// Addendum IX reverses the order used by ordinary subscripts.
		for i := v.Array.Size - 1; i >= 0; i-- {
			if err := visit(active, v, v.Array.Base+i); err != nil {
				return err
			}
		}
		return nil
	}
	address, err := s.locate(v)
	if err != nil {
		return err
	}
	return visit(active, v, address)
}
