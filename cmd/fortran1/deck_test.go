package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

const (
	testdata      = "../../testdata/"
	largestRecord = "1THE LARGEST OF THESE  15 NUMBERS IS   -0.50\n"
)

func TestDeckAcceptance(t *testing.T) {
	decks := []struct {
		id, path string
		hasData  bool
		want     string
	}{
		{"SUM-01", "original/sum", false, "   15\n"},
		{"NEG-01", "original/negative-sum", false, "   -18\n"},
		{"CTRL-01", "original/control", false, "  25\n"},
		{"CTRL-02", "original/choices", false, " ODD  1\n EVEN  2\n ODD  3\n"},
		{"ARR-01", "original/arrays", false, "  11\n  32\n  31\n"},
		{"EQV-01", "original/sharing", false, "    1.0   2.0  30.0   4.0   5.0\n"},
		{"FLOAT-01", "original/floating", false, "    6\n   -3\n    7\n"},
		{"IO-01", "original/formatted", true, "  22 12 21 11\n  11 21 12 22\n X=  1.75 Y=-0.250E 01 END\n"},
		{"FUNC-01A", "adapted/gxxf", false, "    108.2714\n"},
		{"MAX-01A", "adapted/largest", true, largestRecord},
		{"SYM-01A", "adapted/symmetric", true, "   1  2   7.00\n   2  1   7.00\n   2  3  -4.00\n   3  2  -4.00\n"},
		{"ZET-01", "original/standards", false, "     1       1       1\n" +
			"     2       4       8\n" +
			"     3       9      27\n" +
			"     4      16      64\n" +
			"     5      25     125\n" +
			" SUM    55\n"},
	}
	for _, deck := range decks {
		t.Run(deck.id, func(t *testing.T) {
			var data []byte
			if deck.hasData {
				data = readDeckFixture(t, deck.path+".data")
			}
			var stdout bytes.Buffer
			checkDeck(t, deck.path+".deck", bytes.NewReader(data), &stdout, "")
			if got := stdout.String(); got != deck.want {
				t.Fatalf("stdout = %q, want %q", got, deck.want)
			}
		})
	}
}

// IBM's published deck runs without the changes made for MAX-01A.
func TestHistoricalLargestDeck(t *testing.T) {
	data := readDeckFixture(t, "adapted/largest.data")
	var stdout, stderr bytes.Buffer
	code := run([]string{"run", testdata + "historical/largest.deck"}, bytes.NewReader(data), &stdout, &stderr)
	if code != 0 || stdout.String() != largestRecord || stderr.String() != "STOP 77777\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestConsoleDeck(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"all up", nil, " ON\n OFF\n"},
		{"switch 1 down", []string{"--switch", "1"}, " ON\n OFF\n DOWN\n"},
		{"switch 2 down", []string{"--switch=2"}, " ON\n OFF\n"},
		{"several down", []string{"--switch", "3,1"}, " ON\n OFF\n DOWN\n"},
		{"repeated option", []string{"--switch", "1", "--switch", "3"}, " ON\n OFF\n DOWN\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append(append([]string{"run"}, tt.args...), testdata+"original/console.deck")
			var stdout, stderr bytes.Buffer
			code := run(args, strings.NewReader(""), &stdout, &stderr)
			if code != 0 || stdout.String() != tt.want || stderr.String() != "PAUSE 00123\n" {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestDivisionDeck(t *testing.T) {
	deck, err := os.ReadFile(testdata + "original/division.deck")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"run", testdata + "original/division.deck"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 || stdout.String() != " CHECK ON\n" || stderr.Len() != 0 {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}

	// Without a divide check test the same division stops the run.
	path := filepath.Join(t.TempDir(), "untested.deck")
	untested := strings.NewReplacer("IF DIVIDE CHECK 20,40", "GO TO 20", "IF DIVIDE CHECK 30,40", "GO TO 40").Replace(string(deck))
	if err := os.WriteFile(path, []byte(untested), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	code = run([]string{"run", path}, strings.NewReader(""), &stdout, &stderr)
	if want := path + ":3:12: runtime failure: floating-point division by zero\n"; code != 1 || stdout.Len() != 0 || stderr.String() != want {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %q", code, stdout.String(), stderr.String(), want)
	}
}

func TestRejectedDecks(t *testing.T) {
	tests := []struct {
		path, diagnostic, stdout string
	}{
		{"historical/symmetric.fragment", ":1:7: unsupported feature: REWIND statement outside the initial subset", ""},
		{"negative/missing-label.deck", ":4:13: malformed source: undefined branch label 90", ""},
		{"negative/subscript-after-print.deck", ":4:21: runtime failure: subscript 1 of IVAL is 3, outside 1 through 2", " 7\n"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			var stdout bytes.Buffer
			checkDeck(t, test.path, strings.NewReader(""), &stdout, test.diagnostic)
			if stdout.String() != test.stdout {
				t.Fatalf("stdout = %q, want %q", stdout.String(), test.stdout)
			}
		})
	}
}

func TestDeckRepeatedRuns(t *testing.T) {
	// Use different data and include a failed transfer before retrying the
	// same deck in the same CLI process.
	const path = "adapted/largest.deck"
	data := string(readDeckFixture(t, "adapted/largest.data"))
	lastCard := strings.LastIndex(strings.TrimSuffix(data, "\n"), "\n") + 1
	truncated := data[:lastCard]
	runs := []struct {
		data, stdout, diagnostic string
	}{
		{data, largestRecord, ""},
		{truncated, "", ":4:7: runtime failure: data EOF before card 3"},
		{"X15\n", "", `:4:7: runtime failure: data card 1, column 1: invalid decimal integer (I3 field "X15")`},
		{"  2\n  1250   125\n", "1THE LARGEST OF THESE   2 NUMBERS IS   12.50\n", ""},
		{data, largestRecord, ""},
	}
	for i, test := range runs {
		var stdout bytes.Buffer
		checkDeck(t, path, strings.NewReader(test.data), &stdout, test.diagnostic)
		if stdout.String() != test.stdout {
			t.Fatalf("run %d stdout = %q, want %q", i+1, stdout.String(), test.stdout)
		}
	}
}

func TestDeckStreamFailures(t *testing.T) {
	t.Run("reader", func(t *testing.T) {
		input := iotest.ErrReader(errors.New("card reader disconnected"))
		var stdout bytes.Buffer
		checkDeck(t, "adapted/largest.deck", input, &stdout,
			":4:7: host I/O failure: read data card: card reader disconnected")
		if stdout.Len() != 0 {
			t.Fatalf("unexpected stdout %q", stdout.String())
		}
	})
	t.Run("printer", func(t *testing.T) {
		checkDeck(t, "original/sum.deck", strings.NewReader(""), failingPrinter{},
			":5:7: host I/O failure: write printer record: printer disconnected")
	})
}

type failingPrinter struct{}

func (failingPrinter) Write([]byte) (int, error) {
	return 0, errors.New("printer disconnected")
}

func checkDeck(t *testing.T, path string, input io.Reader, stdout io.Writer, diagnostic string) {
	t.Helper()
	var stderr bytes.Buffer
	deckPath := testdata + path
	code := run([]string{"run", deckPath}, input, stdout, &stderr)
	wantCode, wantStderr := 0, ""
	if diagnostic != "" {
		wantCode, wantStderr = 1, deckPath+diagnostic+"\n"
	}
	if code != wantCode || stderr.String() != wantStderr {
		t.Fatalf("%s exit = %d and stderr = %q, want exit %d and stderr %q",
			path, code, stderr.String(), wantCode, wantStderr)
	}
}

func readDeckFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(testdata + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
