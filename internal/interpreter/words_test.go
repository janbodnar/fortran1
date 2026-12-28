package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

const wordFormats = `
   80 FORMAT(6I3)
   81 FORMAT(6F5.1)`

func TestWordTransfers(t *testing.T) {
	cases := []struct{ name, deck, printed string }{
		{"mixed modes in one record", `      I=2
      X=1.5
      WRITE TAPE 3,I,X
      REWIND 3
      READ TAPE 3,J,Y
      PRINT 80,J
      PRINT 81,Y
      STOP`, "  2\n  1.5\n"},
		{"short list moves to the next record", `      DO 10 I=1,2
      J=10*I
   10 WRITE TAPE 3,I,J
      REWIND 3
      READ TAPE 3,K
      READ TAPE 3,L,M
      PRINT 80,K,L,M
      STOP`, "  1  2 20\n"},
		{"skip a record, a mark and a decimal record", `      DO 10 I=1,2
      WRITE TAPE 3,I
   10 END FILE 3
      I=7
      WRITE OUTPUT TAPE 3,80,I
      WRITE TAPE 3,I
      REWIND 3
      READ TAPE 3
      READ TAPE 3
      READ TAPE 3,J
      READ TAPE 3
      READ TAPE 3
      READ TAPE 3,K
      PRINT 80,J,K
      STOP`, "  2  7\n"},
		{"list read before its bound", `      DIMENSION K(3)
      N=2
      WRITE TAPE 3,N,N,N
      REWIND 3
      READ TAPE 3,M,(K(I),I=1,M)
      PRINT 80,M,K(1),K(2)
      STOP`, "  2  2  2\n"},
		{"whole array on tape is reversed", `      DIMENSION K(2,2)
      DO 10 I=1,2
      DO 10 J=1,2
   10 K(I,J)=10*I+J
      WRITE TAPE 3,K
      REWIND 3
      READ TAPE 3,L1,L2,L3,L4
      PRINT 80,L1,L2,L3,L4
      STOP`, " 22 12 21 11\n"},
		{"whole array on a drum keeps its order", `      DIMENSION K(2,2)
      DO 10 I=1,2
      DO 10 J=1,2
   10 K(I,J)=10*I+J
      WRITE DRUM 8,0,K
      READ DRUM 8,0,L1,L2,L3,L4
      PRINT 80,L1,L2,L3,L4
      STOP`, " 11 21 12 22\n"},
		{"drum location is modulo 2048 and wraps", `      I=1
      J=2
      WRITE DRUM 2,4095,I,J
      N=2
      L=2047
      READ DRUM N,L,K
      READ DRUM 2,2048,M
      PRINT 80,K,M
      STOP`, "  1  2\n"},
		{"drums are separate", `      I=1
      J=2
      WRITE DRUM 1,5,I
      WRITE DRUM 2,5,J
      READ DRUM 1,5,K
      PRINT 80,K
      STOP`, "  1\n"},
		{"zero has the same word in both modes", `      I=0
      WRITE TAPE 3,I
      REWIND 3
      READ TAPE 3,X
      PRINT 81,X
      STOP`, "  0.0\n"},
		{"names stay readable after a mode change", `      X=1.5
      WRITE DRUM 1,0,X
      READ DRUM 1,0,I
      WRITE DRUM 1,1,I
      READ DRUM 1,1,Y
      PRINT 81,Y
      STOP`, "  1.5\n"},
		{"BACKSPACE over a binary record", `      I=4
      WRITE TAPE 3,I
      BACKSPACE 3
      READ TAPE 3,J
      PRINT 80,J
      STOP`, "  4\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var printer strings.Builder
			err := RunConfig("deck", strings.NewReader(tt.deck+wordFormats), Config{Printer: &printer})
			if err != nil || printer.String() != tt.printed {
				t.Fatalf("printed %q, error %v, want %q", printer.String(), err, tt.printed)
			}
		})
	}
}

func TestWordRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"list longer than the record", "      I=1\n      WRITE TAPE 3,I\n      REWIND 3\n      READ TAPE 3,J,K", "list is longer than the 1-word record 1 on tape 3", 4, 7},
		{"empty tape", "      READ TAPE 3,I", "tape 3 has no more records", 1, 7},
		{"skip on an empty tape", "      READ TAPE 3", "tape 3 has no more records", 1, 7},
		{"file mark", "      END FILE 3\n      REWIND 3\n      READ TAPE 3,I", "end of file on tape 3", 3, 7},
		{"binary read of decimal", "      I=1\n      WRITE OUTPUT TAPE 3,80,I\n      REWIND 3\n      READ TAPE 3,J", "tape 3, record 1 is decimal, not binary", 4, 7},
		{"decimal read of binary", "      I=1\n      WRITE TAPE 3,I\n      REWIND 3\n      READ INPUT TAPE 3,80,J", "tape 3, record 1 is binary, not decimal", 4, 7},
		{"undefined word", "      WRITE TAPE 3,I", "undefined variable I", 1, 20},
		{"undefined drum list item", "      DIMENSION A(2)\n      WRITE DRUM 1,0,A", "undefined array element A", 2, 22},
		{"label in a word", "   10 ASSIGN 10 TO I\n      WRITE TAPE 3,I", "variable I holds statement label 10", 2, 20},
		{"tape unit", "      N=11\n      READ TAPE N", "tape unit N is 11, outside 1 through 10", 2, 17},
		{"drum below range", "      N=0\n      I=1\n      WRITE DRUM N,0,I", "drum number N is 0, outside 1 through 8", 3, 18},
		{"drum above range", "      N=9\n      READ DRUM N,0,I", "drum number N is 9", 2, 17},
		{"negative location", "      N=-1\n      READ DRUM 1,N,I", "drum location N is -1, outside 0 through 32767", 2, 19},
		{"empty drum location", "      I=1\n      WRITE DRUM 1,5,I\n      READ DRUM 1,2054,J", "drum 1 has no word at location 6", 3, 7},
		{"floating word read as fixed", "      X=1.5\n      WRITE TAPE 3,X\n      REWIND 3\n      READ TAPE 3,I\n      J=I", "which is not a fixed-point number", 5, 9},
		{"fixed word read as floating", "      I=1\n      WRITE DRUM 1,0,I\n      READ DRUM 1,0,X\n      Y=X", "which is not a floating-point number", 4, 9},
		{"element shares a DO index", "      DIMENSION K(1)\n      EQUIVALENCE (K,I)\n      J=1\n      WRITE DRUM 1,0,J\n      DO 10 I=1,2\n   10 READ DRUM 1,0,K", "element of K shares storage with active DO index I", 6, 21},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := RunConfig("deck", strings.NewReader(tt.deck+"\n      STOP"+wordFormats), Config{Printer: &strings.Builder{}})
			var diag *source.Diagnostic
			want := source.Position{File: "deck", Card: tt.card, Column: tt.column}
			if !errors.As(err, &diag) || diag.Position != want || diag.Kind != source.RuntimeFailure || !strings.Contains(diag.Message, tt.message) {
				t.Fatalf("error = %v, want %v containing %q", err, want, tt.message)
			}
		})
	}
}

// Drums start empty on every run, while the caller keeps the tapes.
func TestDrumsStartEmpty(t *testing.T) {
	tapes := new(Tapes)
	first := "      I=1\n      WRITE DRUM 1,0,I\n      WRITE TAPE 3,I\n      STOP"
	if err := RunConfig("deck", strings.NewReader(first), Config{Tapes: tapes}); err != nil {
		t.Fatal(err)
	}
	err := RunConfig("deck", strings.NewReader("      READ DRUM 1,0,I\n      STOP"), Config{Tapes: tapes})
	if err == nil || !strings.Contains(err.Error(), "drum 1 has no word at location 0") {
		t.Errorf("drum: error = %v", err)
	}
	if err := tapes[2].Save(&strings.Builder{}); err == nil || err.Error() != "record 1 is binary" {
		t.Errorf("save: error = %v", err)
	}
}
