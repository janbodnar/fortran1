package interpreter

import "fortran1/internal/syntax"

func (s storage) walkIO(items []syntax.IOItem, visit func(*syntax.Variable, *cell) error) error {
	for _, item := range items {
		switch v := item.(type) {
		case *syntax.Variable:
			if err := s.walkVariable(v, visit); err != nil {
				return err
			}
		case *syntax.ImpliedDO:
			first, frame, err := s.doFrame(v.Bounds)
			if err != nil {
				return err
			}
			index := &s.scalars[v.Bounds.Index.Slot]
			for i := first; i <= frame.last; i += frame.step {
				index.store(float64(i), true)
				if err := s.walkIO(v.Items, visit); err != nil {
					return err
				}
			}
			index.store(0, false)
		}
	}
	return nil
}

func (s storage) walkVariable(v *syntax.Variable, visit func(*syntax.Variable, *cell) error) error {
	if v.Array != nil && len(v.Subscripts) == 0 {
		cells := s.arrayCells(v.Array)
		// Addendum IX reverses the order used by ordinary subscripts.
		for i := len(cells) - 1; i >= 0; i-- {
			if err := visit(v, &cells[i]); err != nil {
				return err
			}
		}
		return nil
	}
	cell, err := s.locate(v)
	if err != nil {
		return err
	}
	return visit(v, cell)
}
