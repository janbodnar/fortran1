package syntax

import (
	"testing"

	"fortran1/internal/source"
)

func TestTapeStatements(t *testing.T) {
	program := parse(t, `      WRITE OUTPUT TAPE 10,90,I
      READ INPUT TAPE N,90,I
      END FILE 1
      REWIND N
      BACKSPACE 3
      REWIND = 2.
      PUNCH 91
      PUNCH 91
      STOP
   90 FORMAT(I3)
   91 FORMAT(3H OK)`)
	devices := map[int]Device{0: OutputTape, 1: InputTape, 6: CardPunch}
	for pc, want := range devices {
		if op, ok := program.Instructions[pc].Op.(*FormattedIO); !ok || op.Device != want {
			t.Errorf("instruction %d = %+v, want device %d", pc, program.Instructions[pc].Op, want)
		}
	}
	for i, want := range []TapeAction{EndFile, Rewind, Backspace} {
		if op, ok := program.Instructions[i+2].Op.(*TapeControl); !ok || op.Action != want {
			t.Errorf("instruction %d = %+v, want action %d", i+2, program.Instructions[i+2].Op, want)
		}
	}
	if _, ok := program.Instructions[5].Op.(*Assignment); !ok {
		t.Errorf("REWIND = 2. parsed as %T", program.Instructions[5].Op)
	}
	if program.Punch.Card != 7 {
		t.Errorf("first PUNCH at %v, want card 7", program.Punch)
	}
}

func TestTapeSourceFailures(t *testing.T) {
	const end = "\n   10 STOP\n   90 FORMAT(I2)"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"unit zero", "      REWIND 0" + end, "tape unit must be 1 through 10", 1, 14},
		{"unit above range", "      END FILE 11" + end, "tape unit must be 1 through 10", 1, 16},
		{"unit missing", "      BACKSPACE" + end, "expected tape unit", 1, 16},
		{"floating unit", "      REWIND X" + end, "tape unit variable X must be fixed-point", 1, 14},
		{"subscripted unit", "      DIMENSION N(2)\n      REWIND N(1)" + end, "unexpected text", 2, 15},
		{"unit in a WRITE", "      WRITE OUTPUT TAPE X,90,I" + end, "tape unit variable X must be fixed-point", 1, 25},
		{"no FORMAT label", "      READ INPUT TAPE 3" + end, "expected ',' after tape unit", 1, 24},
		{"unknown FORMAT label", "      READ INPUT TAPE 3,91,I" + end, "undefined FORMAT label 91", 1, 25},
		{"mode of PUNCH item", "      PUNCH 90,X" + end, "I FORMAT requires a fixed-point PUNCH item", 1, 16},
		{"tape read of a DO index", "      DO 10 I=1,2\n      READ INPUT TAPE 3,90,I" + end, "READ INPUT TAPE redefines active DO index I", 2, 28},
		{"last statement", "      REWIND 3", "last executable statement must be", 1, 7},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
	for statement, column := range map[string]int{"READ TAPE 3,I": 7, "WRITE TAPE 3,I": 7, "READ DRUM 1,0,I": 7, "WRITE DRUM 1,0,I": 7} {
		requireFailure(t, "      "+statement+end, source.Unsupported, 1, column, "statement")
	}
}
