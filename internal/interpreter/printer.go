package interpreter

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// integerRecord returns the full logical record, including the column that
// served as printer carriage control.
func integerRecord(value int64, width int) (string, error) {
	digits := strconv.FormatInt(value, 10)
	if len(digits) > width {
		return "", fmt.Errorf("value %d does not fit I%d", value, width)
	}
	return strings.Repeat(" ", width-len(digits)) + digits, nil
}

func writeRecord(printer io.Writer, record string) error {
	line := record + "\n"
	n, err := io.WriteString(printer, line)
	if err == nil && n != len(line) {
		return io.ErrShortWrite
	}
	return err
}
