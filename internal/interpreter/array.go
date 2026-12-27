package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// arrayCells exposes storage order for traversal. Formatted whole-array
// transfers will consume this slice from the last cell to the first.
func (s storage) arrayCells(array *syntax.Array) []cell {
	return s.arrays[array.Base : array.Base+array.Size]
}

func (s storage) locate(variable *syntax.Variable) (*cell, error) {
	array := variable.Array
	if array == nil {
		return &s.scalars[variable.Slot], nil
	}
	offset := 0
	for i, sub := range variable.Subscripts {
		axis := array.Axes[i]
		value := int64(sub.Offset)
		if sub.Index != nil {
			index, err := s.load(sub.Index)
			if err != nil {
				return nil, err
			}
			value += int64(sub.Scale) * int64(index)
		}
		if value < 1 || value > int64(axis.Extent) {
			return nil, &source.Diagnostic{
				Position: sub.Position,
				Kind:     source.RuntimeFailure,
				Message:  fmt.Sprintf("subscript %d of %s is %d, outside 1 through %d", i+1, array.Name, value, axis.Extent),
			}
		}
		offset += (int(value) - 1) * axis.Stride
	}
	return &s.arrayCells(array)[offset], nil
}
