package source

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestCardAssembly(t *testing.T) {
	initial := " 1  20I = " + strings.Repeat(" ", 61) + "1" + "id$1  80"
	deck := initial + "\r\n" + "C ignored comment\r\n" +
		strings.Repeat(" ", 72) + "sequence\n" + "\n" +
		"     + + 2\r\n      STOP"
	stmts, err := ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	if len(stmts) != 2 || stmts[0].Text != "I=1+2" || stmts[1].Text != "STOP" {
		t.Fatalf("statements = %+v", stmts)
	}
	if stmts[1].Label != nil {
		t.Fatalf("STOP label = %+v", stmts[1].Label)
	}
	if label := stmts[0].Label; label == nil || label.Value != 12 || label.Position != pos(1, 2) {
		t.Fatalf("label = %+v", label)
	}
	want := []Position{pos(1, 7), pos(1, 9), pos(1, 72), pos(5, 8), pos(5, 10)}
	if !reflect.DeepEqual(stmts[0].Positions, want) {
		t.Fatalf("positions = %v, want %v", stmts[0].Positions, want)
	}
}

func TestContinuationLimit(t *testing.T) {
	initial := "      " + strings.Repeat("A", 66) + "\n"
	continued := "     /" + strings.Repeat("B", 66) + "\n"
	deck := initial + strings.Repeat(continued, 9)
	stmts, err := ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	if len(stmts) != 1 || len(stmts[0].Text) != 660 || stmts[0].Positions[659] != pos(10, 72) {
		t.Fatalf("failed to assemble all 660 columns")
	}
	checkDiagnostic(t, deck+continued, pos(11, 6), "nine continuations")
}

func TestCardCharactersAndZeroLabel(t *testing.T) {
	stmts, err := ReadDeck("deck", strings.NewReader("000000I\n     1D=.+-*/(1,2)"))
	if err != nil {
		t.Fatal(err)
	}
	stmt := stmts[0]
	if stmt.Label == nil || stmt.Label.Value != 0 || stmt.Label.Position != pos(1, 1) {
		t.Fatalf("zero label = %+v", stmt.Label)
	}
	if stmt.Text != "ID=.+-*/(1,2)" || stmt.Tokens[0].Text != "ID" || stmt.Positions[1] != pos(2, 7) {
		t.Fatalf("continued token = %+v", stmt)
	}
}

func TestHollerith(t *testing.T) {
	initial := "   20 F O R M A T ( 5"
	deck := initial + strings.Repeat(" ", 68-len(initial)) + "H$ Aignored!\n" +
		"C ignored\n     1B )"
	stmts, err := ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	stmt := stmts[0]
	if stmt.Text != "FORMAT(5H$ AB )" {
		t.Fatalf("text = %q", stmt.Text)
	}
	want := []Token{
		{Kind: Letters, Offset: 0, Text: "FORMAT"},
		{Kind: Punctuation, Offset: 6, Text: "("},
		{Kind: Hollerith, Offset: 7, Text: "5H$ AB "},
		{Kind: Punctuation, Offset: 14, Text: ")"},
	}
	if !reflect.DeepEqual(stmt.Tokens, want) {
		t.Fatalf("tokens = %+v, want %+v", stmt.Tokens, want)
	}
	if got := stmt.Positions[9:15]; !reflect.DeepEqual(got, []Position{
		pos(1, 70), pos(1, 71), pos(1, 72), pos(3, 7), pos(3, 8), pos(3, 9),
	}) {
		t.Fatalf("Hollerith and closing parenthesis positions = %v", got)
	}
}

func TestHollerithPaddingAndDelimiters(t *testing.T) {
	deck := "   20 FORMAT(4H\n     1)\n   30 FORMAT(4H,)/$2H A,I5)"
	stmts, err := ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	if stmts[0].Text != "FORMAT(4H    )" || stmts[0].Positions[9] != pos(1, 16) {
		t.Fatalf("padded Hollerith = %+v", stmts[0])
	}
	for i, want := range []string{"4H,)/$", "2H A"} {
		if got := stmts[1].Tokens[2+i]; got.Kind != Hollerith || got.Text != want {
			t.Fatalf("Hollerith token = %+v, want %q", got, want)
		}
	}
}

func TestBadCards(t *testing.T) {
	tests := []struct {
		name, deck string
		position   Position
		message    string
	}{
		{"wide", strings.Repeat(" ", 81), pos(1, 81), "80 columns"},
		{"very wide", "C" + strings.Repeat(" ", 5000), pos(1, 81), "80 columns"},
		{"tab", "      I\t=1", pos(1, 8), "tab"},
		{"tab in comment", "C\t", pos(1, 2), "tab"},
		{"non ASCII", "      I=é", pos(1, 9), "ASCII"},
		{"bare CR", "      STOP\r", pos(1, 11), "ASCII"},
		{"orphan", "C comment\n     1STOP", pos(2, 6), "orphan"},
		{"continuation label", "      I=\n  10 11", pos(2, 3), "label"},
		{"bad label", " AB   STOP", pos(1, 2), "digit"},
		{"label range", "327680STOP", pos(1, 1), "32767"},
		{"missing statement", "    10", pos(1, 7), "missing statement"},
		{"bad punch", "      I=\n     1  a", pos(2, 9), "character"},
		{"dollar outside text", "      I=$", pos(1, 9), "Hollerith"},
		{"dollar mark", "      I=\n     $1", pos(2, 6), "Hollerith"},
		{"invalid Hollerith character", "   20 FORMAT(1H!)", pos(1, 16), "Hollerith character"},
		{"incomplete Hollerith", "   20 FORMAT(\n     170H", pos(2, 9), "Hollerith count"},
		{"oversized Hollerith", "   20 FORMAT(99999999999999999999999H", pos(1, 37), "Hollerith count"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkDiagnostic(t, tt.deck, tt.position, tt.message)
		})
	}
}

func checkDiagnostic(t *testing.T, deck string, at Position, message string) {
	t.Helper()
	stmts, err := ReadDeck("deck", strings.NewReader(deck))
	var diag *Diagnostic
	if stmts != nil || !errors.As(err, &diag) || diag.Kind != MalformedSource ||
		diag.Position != at || !strings.Contains(diag.Error(), at.String()+": ") ||
		!strings.Contains(diag.Message, message) {
		t.Fatalf("statements = %v, error = %v, want %s and %q", stmts, err, at, message)
	}
}

func TestReadFailure(t *testing.T) {
	deck := io.MultiReader(strings.NewReader("      STOP\n"), failingReader{})
	_, err := ReadDeck("deck", deck)
	var diag *Diagnostic
	if !errors.Is(err, io.ErrUnexpectedEOF) || !errors.As(err, &diag) ||
		diag.Kind != HostIO || diag.Position != pos(2, 1) {
		t.Fatalf("read error = %+v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestSummationDeckLexing(t *testing.T) {
	deck, err := os.Open("../../testdata/original/sum.deck")
	if err != nil {
		t.Fatal(err)
	}
	defer deck.Close()
	stmts, err := ReadDeck(deck.Name(), deck)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ISUM=0", "DO10I=1,5", "ISUM=ISUM+I", "CONTINUE",
		"PRINT20,ISUM", "FORMAT(I5)", "STOP"}
	if len(stmts) != len(want) {
		t.Fatalf("got %d statements, want %d", len(stmts), len(want))
	}
	for i, stmt := range stmts {
		if stmt.Text != want[i] {
			t.Errorf("statement %d text = %q, want %q", i+1, stmt.Text, want[i])
		}
	}
	if stmts[3].Label == nil || stmts[3].Label.Value != 10 ||
		stmts[5].Label == nil || stmts[5].Label.Value != 20 {
		t.Fatalf("missing SUM-01 labels")
	}
}

func TestKeywordPrefixesStayLexical(t *testing.T) {
	stmts, err := ReadDeck("deck", strings.NewReader("      DO 10 I=1,5\n      DO10I=1.5\n      STOPX=1\n      FORMAT(I5)=1"))
	if err != nil {
		t.Fatal(err)
	}
	prefix := []Token{{Kind: Letters, Offset: 0, Text: "DO"}, {Kind: Digits, Offset: 2, Text: "10"},
		{Kind: Letters, Offset: 4, Text: "I"}, {Kind: Punctuation, Offset: 5, Text: "="}}
	for _, stmt := range stmts[:2] {
		if !reflect.DeepEqual(stmt.Tokens[:4], prefix) {
			t.Fatalf("DO prefix tokens = %+v", stmt.Tokens)
		}
	}
	if stmts[2].Tokens[0].Text != "STOPX" || stmts[3].Tokens[0].Kind != Letters {
		t.Fatalf("keyword-like names were classified")
	}
}

func pos(card, column int) Position {
	return Position{File: "deck", Card: card, Column: column}
}
