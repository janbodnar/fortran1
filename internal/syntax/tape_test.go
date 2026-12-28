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
}

func TestWordStatements(t *testing.T) {
	program := parse(t, `      DIMENSION A(3)
      WRITE TAPE 10,I,(A(J),J=1,3)
      READ TAPE N,A
      READ TAPE 3
      WRITE DRUM 8,32767,A,X
      READ DRUM I,J,X,A
      STOP`)
	want := []struct {
		device Device
		items  int
	}{{OutputWordTape, 2}, {InputWordTape, 1}, {InputWordTape, 0}, {OutputDrum, 2}, {InputDrum, 2}}
	for pc, want := range want {
		op, ok := program.Instructions[pc].Op.(*WordIO)
		if !ok || op.Device != want.device || len(op.Items) != want.items || (op.Location != nil) != want.device.Drum() {
			t.Errorf("instruction %d = %+v, want %+v", pc, program.Instructions[pc].Op, want)
		}
	}
}

func TestWordSourceFailures(t *testing.T) {
	const end = "\n   10 STOP"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"WRITE TAPE without a list", "      WRITE TAPE 3" + end, "expected ',' and a list after tape unit", 1, 19},
		{"tape unit above range", "      READ TAPE 11" + end, "tape unit must be 1 through 10", 1, 17},
		{"floating tape unit", "      READ TAPE X,I" + end, "tape unit variable X must be fixed-point", 1, 17},
		{"constant in a list", "      WRITE TAPE 3,5" + end, "expected a variable name", 1, 20},
		{"drum zero", "      READ DRUM 0,1,I" + end, "drum number must be 1 through 8", 1, 17},
		{"drum above range", "      READ DRUM 9,1,I" + end, "drum number must be 1 through 8", 1, 17},
		{"floating drum number", "      READ DRUM X,1,I" + end, "drum number variable X must be fixed-point", 1, 17},
		{"drum without a location", "      WRITE DRUM 1" + end, "expected ',' after drum number", 1, 19},
		{"floating location", "      WRITE DRUM 1,X,I" + end, "drum location variable X must be fixed-point", 1, 20},
		{"location above range", "      WRITE DRUM 1,32768,I" + end, "drum location exceeds 32767", 1, 20},
		{"drum without a list", "      READ DRUM 1,0" + end, "expected ',' and a list after drum location", 1, 20},
		{"subscript in a drum list", "      DIMENSION A(3)\n      WRITE DRUM 1,0,X,A(1)" + end, "WRITE DRUM takes only names without subscripts", 2, 25},
		{"implied DO in a drum list", "      DIMENSION A(3)\n      READ DRUM 1,0,(A(I),I=1,3)" + end, "READ DRUM takes only names without subscripts", 2, 21},
		{"tape read of a DO index", "      DO 10 I=1,2\n      READ TAPE 3,I" + end, "READ TAPE redefines active DO index I", 2, 19},
		{"drum read of a DO bound", "      DO 10 I=1,N\n      READ DRUM 1,0,N" + end, "READ DRUM redefines active DO parameter N", 2, 21},
		{"last statement", "      WRITE TAPE 3,I", "last executable statement must be", 1, 7},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
}
