package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

// locate returns the address of a variable or an array element.
func (s storage) locate(variable *syntax.Variable) (int, error) {
	array := variable.Array
	if array == nil {
		return s.program.Addresses[variable.Slot], nil
	}
	offset := 0
	for i, sub := range variable.Subscripts {
		axis := array.Axes[i]
		value := int64(sub.Offset)
		if sub.Index != nil {
			index, err := s.load(sub.Index)
			if err != nil {
				return 0, err
			}
			value += int64(sub.Scale) * int64(index)
		}
		if value < 1 || value > int64(axis.Extent) {
			return 0, &source.Diagnostic{
				Position: sub.Position,
				Kind:     source.RuntimeFailure,
				Message:  fmt.Sprintf("subscript %d of %s is %d, outside 1 through %d", i+1, array.Name, value, axis.Extent),
			}
		}
		offset += (int(value) - 1) * axis.Stride
	}
	return array.Base + offset, nil
}
