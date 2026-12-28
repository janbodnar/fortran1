package interpreter

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestSummationPartialSums(t *testing.T) {
	deck := string(fixture(t, "sum.deck"))
	// Use a derived deck with a PRINT inside the range to observe each value.
	traced := strings.Replace(deck, "   10 CONTINUE\n", "      PRINT 20, ISUM\n   10 CONTINUE\n", 1)
	want := "    1\n    3\n    6\n   10\n   15\n   15\n"
	if got := runText(t, traced); got != want {
		t.Fatalf("partial and final sum records = %q, want %q", got, want)
	}
}

func TestOriginalDecks(t *testing.T) {
	for _, deck := range []struct{ name, want string }{
		{"sum", "   15\n"},
		{"negative-sum", "   -18\n"},
	} {
		t.Run(deck.name, func(t *testing.T) {
			source := string(fixture(t, deck.name+".deck"))
			for i := 0; i < 2; i++ {
				if got := runText(t, source); got != deck.want {
					t.Fatalf("run %d stdout = %q, want %q", i+1, got, deck.want)
				}
			}
		})
	}
}

func TestFixedArithmetic(t *testing.T) {
	cases := []struct{ expr, want string }{
		{"32767", " 32767\n"},
		{"-32767", "-32767\n"},
		{"32767+1", "     0\n"},
		{"-32767-1", "     0\n"},
		{"-32767-2", "    -1\n"},
		{"32767*32767", "     1\n"},
		{"(-32767)*32767", "    -1\n"},
		{"(32767+1)/2", "     0\n"},
		{"-7/2", "    -3\n"},
		{"7/(-2)", "    -3\n"},
		{"-7/(-2)", "     3\n"},
		{"-0", "     0\n"},
		{"-18/3*2+(-1)-4-5", "   -22\n"},
		{"2+3*4", "    14\n"},
		{"(2+3)*4", "    20\n"},
	}
	for _, tt := range cases {
		t.Run(tt.expr, func(t *testing.T) {
			deck := "      I=" + tt.expr + "\n      PRINT 0,I\n    0 FORMAT(I6)\n      STOP"
			if got := runText(t, deck); got != tt.want {
				t.Fatalf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoopBoundariesAndStop(t *testing.T) {
	deck := "      DO 10 I=32767,32767\n      K=I\n      CONTINUE\n   10 CONTINUE\n" +
		"      DO 20 I=1,2\n      K=K+I\n   20 CONTINUE\n      I=7\n" +
		"      PRINT 30,K\n      PRINT 30,I\n      STOP\n      PRINT 30,I\n" +
		"      STOP\n   30 FORMAT(I1)"
	if got := runText(t, deck); got != "2\n7\n" {
		t.Fatalf("stdout = %q, want two one-column records", got)
	}
}

func TestRunFailures(t *testing.T) {
	cases := []struct {
		name, deck, message, printed string
		kind                         source.DiagnosticKind
		card, column                 int
	}{
		{
			"division after output", "      I=7\n      PRINT 10,I\n      I=I/\n     1(32767+1)\n   10 FORMAT(I2)\n      STOP",
			"division by zero", " 7\n", source.RuntimeFailure, 3, 10,
		},
		{
			"uninitialized expression", "      I=J\n      STOP",
			"undefined variable J", "", source.RuntimeFailure, 1, 9,
		},
		{
			"uninitialized print", "      PRINT 10,I\n   10 FORMAT(I2)\n      STOP",
			"undefined variable I", "", source.RuntimeFailure, 1, 16,
		},
		{
			"index undefined after loop", "      I=3\n      DO 10 I=1,1\n   10 CONTINUE\n      PRINT 20,I\n   20 FORMAT(I2)\n      STOP",
			"undefined variable I", "", source.RuntimeFailure, 4, 16,
		},
		{
			"narrow field after output", "      I=7\n      PRINT 10,I\n      I=-1\n      PRINT 10,I\n   10 FORMAT(I1)\n      STOP",
			"value -1 does not fit I1", "7\n", source.RuntimeFailure, 4, 7,
		},
		{
			"preflight failure", "      I=1\n      PRINT 10,I\n      PRINT 20,I\n   10 FORMAT(I1)\n      STOP",
			"undefined FORMAT label 20", "", source.MalformedSource, 3, 13,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := Run("deck", strings.NewReader(tt.deck), &out)
			var diag *source.Diagnostic
			if !errors.As(err, &diag) || diag.Kind != tt.kind ||
				diag.Position != (source.Position{File: "deck", Card: tt.card, Column: tt.column}) ||
				!strings.Contains(diag.Message, tt.message) || out.String() != tt.printed {
				t.Fatalf("stdout = %q, error = %v, want %q and %s", out.String(), err, tt.printed, tt.message)
			}
		})
	}
}

func TestPrinterWriteFailure(t *testing.T) {
	deck := "      I=1\n      PRINT 10,I\n      PRINT 10,I\n      STOP\n   10 FORMAT(I2)"
	writeErr := errors.New("printer offline")
	for _, tc := range []struct {
		name  string
		got   error
		cause error
	}{
		{"writer error", writeErr, writeErr},
		{"short write", nil, io.ErrShortWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			var writes int
			printer := writerFunc(func(record []byte) (int, error) {
				writes++
				if writes == 1 {
					return out.Write(record)
				}
				return 0, tc.got
			})
			err := Run("deck", strings.NewReader(deck), printer)
			var diag *source.Diagnostic
			if !errors.As(err, &diag) || diag.Kind != source.HostIO ||
				diag.Position != (source.Position{File: "deck", Card: 3, Column: 7}) ||
				!errors.Is(err, tc.cause) || writes != 2 || out.String() != " 1\n" {
				t.Fatalf("stdout = %q, write calls = %d, error = %v", out.String(), writes, err)
			}
		})
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/original/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func runText(t *testing.T, deck string) string {
	t.Helper()
	var out strings.Builder
	if err := Run("deck", strings.NewReader(deck), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
