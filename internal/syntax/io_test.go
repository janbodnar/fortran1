package syntax

import (
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestFormatFields(t *testing.T) {
	program := parse(t, "   10 FORMAT(1H+2(I3,-1PF6.12)/E10.3,4H ,)/)\n      PRINT 10\n      STOP")
	format := program.Formats[10]
	fields := format.Fields
	if format.Reversion != 1 || len(fields) != 5 || fields[0].Text != "+" ||
		fields[1].Repeat != 2 || len(fields[1].Group) != 3 || fields[1].Group[1].Scale != -1 ||
		fields[1].Group[2].Decimals != 2 || fields[2].Kind != '/' ||
		fields[3].Kind != 'E' || fields[4].Text != " ,)/" {
		t.Fatalf("incorrect FORMAT: %+v", format)
	}
}

func TestIOBindingFailures(t *testing.T) {
	tests := []struct {
		deck, message string
	}{
		{"      READ 10,I\n", "undefined FORMAT label 10"},
		{"   10 CONTINUE\n      READ 10,I\n", "is not a FORMAT statement"},
		{"      READ 10,I\n   10 FORMAT(F6.2)\n", "floating-point READ item"},
		{"      DO 20 I=1,2\n      READ 10,I\n   20 CONTINUE\n   10 FORMAT(I2)\n", "READ redefines active DO index I"},
		{"      READ 10,(I,I=1,2)\n   10 FORMAT(I2)\n", "READ redefines active DO index I"},
		{"      PRINT 10,(J,J=1,2,0)\n   10 FORMAT(I2)\n", "increment must be positive"},
		{"      PRINT 10,(J,J=1,A)\n   10 FORMAT(I2)\n", "DO parameter A must be fixed-point"},
		{"      PRINT 10,(J,J=1,2\n   10 FORMAT(I2)\n", "expected ')' after implied DO bounds"},
		{"   10 FORMAT(2((I2)))\n", "only one level"},
		{"   10 FORMAT(0I2)\n", "count must be positive"},
		{"   10 FORMAT(F6)\n", "expected '.' before FORMAT precision"},
		{"   10 FORMAT(F6.)\n", "expected FORMAT precision"},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			_, err := Parse(read(t, tt.deck+"      STOP"))
			diag, ok := err.(*source.Diagnostic)
			if !ok || diag.Kind != source.MalformedSource || !strings.Contains(diag.Message, tt.message) {
				t.Fatalf("got %v, want malformed source with %q", err, tt.message)
			}
		})
	}
}

func TestUnknownFormatDescriptor(t *testing.T) {
	_, err := Parse(read(t, "   10 FORMAT(1X,I2)\n      STOP"))
	diag, ok := err.(*source.Diagnostic)
	if !ok || diag.Kind != source.Unsupported || diag.Message != "FORMAT descriptor X is not part of FORTRAN I" {
		t.Fatalf("got %v, want an unsupported FORMAT descriptor", err)
	}
}
