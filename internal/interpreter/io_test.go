package interpreter

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestFormattedTransfers(t *testing.T) {
	tests := []struct {
		name, deck, data, want string
	}{
		{
			"nested array order and new READ bounds",
			"      DIMENSION IMAT(2,2)\n      READ 10,K,(IMAT(I,1),I=1,K)\n" +
				"      READ 10,IMAT(2,2),IMAT(1,2)\n" +
				"      PRINT 20,IMAT\n      PRINT 20,((IMAT(I,J),I=1,2),J=1,2)\n" +
				"   10 FORMAT(3I2)\n   20 FORMAT(4I3)\n      STOP",
			" 2 112IGNORE\r\n 413",
			"  4 13 12  1\n  1 12 13  4\n",
		},
		{
			"whole-array READ and a later element subscript",
			"      DIMENSION IA(3)\n      READ 10,IA\n      READ 10,I,IA(I)\n" +
				"      PRINT 10,(IA(J),J=1,3)\n   10 FORMAT(3I2)\n      STOP",
			"33 2 1\n 217",
			" 11733\n",
		},
		{
			"format end and next numeric field terminate after trailing text",
			"      I=7\n      PRINT 10,I\n      PRINT 20,I\n      PRINT 30\n" +
				"   10 FORMAT(I2,4H A  )\n   20 FORMAT(I2,4H B  I1,4HNOPE)\n" +
				"   30 FORMAT(7HHEL LO )\n      STOP",
			"", " 7 A  \n 7 B  \nHEL LO \n",
		},
		{
			"last group reversion includes its repetition",
			"      DIMENSION IA(7)\n      READ 10,(IA(I),I=1,7)\n" +
				"      PRINT 20,(IA(I),I=1,7)\n   10 FORMAT(I1/2(I1,1H )/I1)\n" +
				"   20 FORMAT(I1/2(I1,1H )/I1)\n      STOP",
			"1\n2 3 \n4\n5 6 \n7\n", "1\n2 3 \n4\n5 6 \n7\n",
		},
		{
			"repeated Hollerith shares its text and READ card padding",
			"      READ 10\n      PRINT 10\n      PRINT 20\n" +
				"   10 FORMAT(2(3HOLD))\n   20 FORMAT(4HKEEP)\n      STOP",
			"NEWX", "X  X  \nKEEP\n",
		},
		{
			"slashes discard input, emit blank records and run after exhaustion",
			"      READ 10,I,J\n      PRINT 10,I,J\n      PRINT 20,I\n" +
				"   10 FORMAT(I2//I2)\n   20 FORMAT(I2/4HDONE/I1)\n      STOP",
			"11EXTRA\nSKIP\n12EXTRA\n", "11\n\n12\n11\nDONE\n",
		},
		{
			"trailing slash and reversion do not advance twice",
			"      READ 10,I,J\n      PRINT 10,I,J\n   10 FORMAT(I1/)\n      STOP",
			"1\n2\n", "1\n2\n",
		},
		{
			"integer modulo, signs and embedded blanks",
			"      READ 10,I,J,K,L\n      PRINT 20,I,J,K,L\n" +
				"   10 FORMAT(I7,I4,I5,I2)\n   20 FORMAT(4I6)\n      STOP",
			" -32769+1 2  - 7", "    -1   102    -7     0\n",
		},
		{
			"implicit and explicit decimals, exponent forms, and output scaling",
			"      READ 10,A,B,C,D,E,G\n      PRINT 20,A,B,C,D,E,G\n" +
				"   10 FORMAT(2F7.2,3E9.3,1PF6.0)\n" +
				"   20 FORMAT(F7.2,-1PF7.3,0P2E10.3,1PE10.3,F6.1)\n      STOP",
			"   0125  -2.50  125E 02    375-2    5.E+1    15",
			"   1.25 -0.250 0.125E 02 0.375E-02 5.000E 01  15.0\n",
		},
		{
			"rounding carries into the exponent, precision modulo ten",
			"      A=9.9999\n      B=-1.125\n      C=0.\n      PRINT 10,A,B,C\n" +
				"   10 FORMAT(E10.13,F6.12,E9.2)\n      STOP",
			"", " 0.100E 02 -1.13 0.00E 00\n",
		},
		{
			"formatted statement is a DO terminal and shares the reader",
			"      DO 40 J=1,2\n      READ 10,I\n   40 PRINT 10,I\n" +
				"   10 FORMAT(I2)\n      STOP",
			"12\n34\n", "12\n34\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := RunWithData("deck", strings.NewReader(tt.deck), strings.NewReader(tt.data), &out)
			if err != nil || out.String() != tt.want {
				t.Fatalf("error %v, got %q, want %q", err, out.String(), tt.want)
			}
		})
	}
}

func TestFormattedTransferFailures(t *testing.T) {
	tests := []struct {
		deck, data, message, want string
	}{
		{"      READ 10,I,J\n   10 FORMAT(I2/I2)\n      STOP", "12\n", "data EOF before card 2", ""},
		{"      READ 10,I\n   10 FORMAT(I2)\n      STOP", "X1\n", "data card 1, column 1: invalid decimal integer", ""},
		{"      READ 10,X\n   10 FORMAT(E7.2)\n      STOP", " 12E-99", "floating-point underflow", ""},
		{"      READ 10,X\n   10 FORMAT(E7.2)\n      STOP", "   12E+", "invalid decimal exponent", ""},
		{"      READ 10,I\n   10 FORMAT(I73)\n      STOP", "", "exceeds 72 data columns", ""},
		{"      READ 10,I\n   10 FORMAT(I1)\n      STOP", strings.Repeat("0", 81), "exceeds 80 columns", ""},
		{"      I=1\n      PRINT 10,I,I\n   10 FORMAT(2I61)\n      STOP", "", "exceeds 120 columns", ""},
		{"      I=1\n      PRINT 10,I\n   10 FORMAT(1H )\n      STOP", "", "FORMAT reversion has no numeric field", ""},
		{"      I=1\n      PRINT 10,I,I\n   10 FORMAT(I1,(1HX))\n      STOP", "", "FORMAT reversion has no numeric field", ""},
		{"      I=1\n      PRINT 10,I,I\n   10 FORMAT(I1/F6.2)\n      STOP", "", "F FORMAT mode does not match I", "1\n"},
		{"      X=1.5\n      PRINT 10,X\n   10 FORMAT(F3.2)\n      STOP", "", "does not fit F3.2", ""},
		{"      X=1.5\n      PRINT 10,X\n   10 FORMAT(E6.2)\n      STOP", "", "does not fit E6.2", ""},
		{"      PRINT 10,(I,I=1,2)\n      PRINT 10,I\n   10 FORMAT(2I2)\n      STOP", "", "undefined variable I", " 1 2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			var out bytes.Buffer
			err := RunWithData("deck", strings.NewReader(tt.deck), strings.NewReader(tt.data), &out)
			var diag *source.Diagnostic
			if !errors.As(err, &diag) || diag.Kind != source.RuntimeFailure ||
				!strings.Contains(diag.Message, tt.message) || out.String() != tt.want {
				t.Fatalf("error %v, output %q, want %q and output %q", err, out.String(), tt.message, tt.want)
			}
		})
	}
}

type failedDataReader struct{ err error }

func (r failedDataReader) Read([]byte) (int, error) { return 0, r.err }

func TestFormattedInputReaderFailure(t *testing.T) {
	deck := "      READ 10,I\n   10 FORMAT(I1)\n      STOP"
	cause := errors.New("card reader disconnected")
	err := RunWithData("deck", strings.NewReader(deck), failedDataReader{cause}, io.Discard)
	var diag *source.Diagnostic
	if !errors.As(err, &diag) || diag.Kind != source.HostIO || diag.Position.Card != 1 || !errors.Is(err, cause) {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestFormattedRecordBoundaries(t *testing.T) {
	deck := "      READ 10,I\n      PRINT 20,I\n   10 FORMAT(I72)\n   20 FORMAT(1H+I119)\n      STOP"
	card := strings.Repeat(" ", 70) + "42IGNOREME"
	want := "+" + strings.Repeat(" ", 117) + "42\n"
	var out bytes.Buffer
	if err := RunWithData("deck", strings.NewReader(deck), strings.NewReader(card), &out); err != nil || out.String() != want {
		t.Fatalf("error %v, got %q, want %q", err, out.String(), want)
	}
}

func TestFormattedRecordWriteFailure(t *testing.T) {
	deck := "      I=1\n      PRINT 10,I,I\n   10 FORMAT(I2/I2)\n      STOP"
	var out bytes.Buffer
	printer := rejectSecondRecord{first: &out}
	err := Run("deck", strings.NewReader(deck), printer)
	var diag *source.Diagnostic
	if !errors.As(err, &diag) || diag.Kind != source.HostIO ||
		diag.Position.Card != 2 || !errors.Is(err, io.ErrShortWrite) || out.String() != " 1\n" {
		t.Fatalf("unexpected error %v and output %q", err, out.String())
	}
}

type rejectSecondRecord struct{ first *bytes.Buffer }

func (w rejectSecondRecord) Write(record []byte) (int, error) {
	if w.first.Len() != 0 {
		return 0, nil
	}
	return w.first.Write(record)
}
