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
		{"SYM-01B", "adapted/symmetric-tape", true, "   1  2   7.00\n   2  1   7.00\n   2  3  -4.00\n   3  2  -4.00\n"},
		{"WORD-01", "original/words", false, "    1.0   2.0   3.0\n"},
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

func TestTapeDeck(t *testing.T) {
	dir := t.TempDir()
	cards, saved := filepath.Join(dir, "cards.data"), filepath.Join(dir, "tape.txt")
	deck := testdata + "original/tape.deck"

	var stdout, stderr bytes.Buffer
	code := run([]string{"run", deck}, strings.NewReader(""), &stdout, &stderr)
	want := deck + ":11:7: host I/O failure: PUNCH needs the option --punch\n"
	if code != 1 || stdout.Len() != 0 || stderr.String() != want {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %q", code, stdout.String(), stderr.String(), want)
	}

	stderr.Reset()
	code = run([]string{"run", "--punch", cards, "--save-tape", "3=" + saved, deck}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 || stdout.String() != "    3\n    1\n" || stderr.Len() != 0 {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	requireFile(t, cards, "  3  1\n")
	// The file mark after record 3 ends the saved file.
	requireFile(t, saved, "    1\n    2\n    3\n")

	// The punched cards and the saved tape are input for a second deck.
	second := filepath.Join(dir, "second.deck")
	text := `      READ 10,J,K
      READ INPUT TAPE 7,20,L
      READ INPUT TAPE 7,20,M
      PRINT 30,J,K,L,M
      STOP
   10 FORMAT(2I3)
   20 FORMAT(I5)
   30 FORMAT(4I3)
`
	if err := os.WriteFile(second, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	input, err := os.Open(cards)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	stdout.Reset()
	code = run([]string{"run", "--load-tape", "7=" + saved, second}, input, &stdout, &stderr)
	if code != 0 || stdout.String() != "  3  1  1  2\n" || stderr.Len() != 0 {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

// A run that fails leaves the device files as far as possible untouched.
func TestDeviceFileFailures(t *testing.T) {
	const punch = "      I=1\n      PUNCH 10,I\n   10 FORMAT(I3)\n"
	const write = "      I=1\n      WRITE OUTPUT TAPE 2,10,I\n   10 FORMAT(I3)\n"
	cases := []struct {
		name, deck, option, before, after, message string
	}{
		{"source error keeps cards", punch + "      GO TO 99\n", "--punch=FILE", "old\n", "old\n", "undefined branch label 99"},
		{"runtime error keeps punched cards", punch + "      J=K\n      STOP\n", "--punch=FILE", "old\n", "  1\n", "undefined variable K"},
		{"runtime error keeps the tape file", write + "      J=K\n      STOP\n", "--save-tape=2=FILE", "old\n", "old\n", "undefined variable K"},
		{"binary tape cannot be saved", "      I=1\n      WRITE TAPE 2,I\n      STOP\n", "--save-tape=2=FILE", "old\n", "old\n", "host I/O failure: save tape 2: record 1 is binary"},
		{"long tape record", write + "      STOP\n", "--load-tape=2=FILE", "OK\n" + strings.Repeat("9", 121) + "\n", "", "FILE:2:121: host I/O failure: load tape record: exceeds 120 columns"},
		{"unprintable tape record", write + "      STOP\n", "--load-tape=2=FILE", "A\tB\n", "", "FILE:1:2: host I/O failure: load tape record: expected printable ASCII"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			deck, file := filepath.Join(dir, "test.deck"), filepath.Join(dir, "device")
			for path, text := range map[string]string{deck: tt.deck, file: tt.before} {
				if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"run", strings.Replace(tt.option, "FILE", file, 1), deck}, strings.NewReader(""), &stdout, &stderr)
			message := strings.Replace(tt.message, "FILE", file, 1)
			if code != 1 || !strings.Contains(stderr.String(), message) {
				t.Fatalf("exit = %d, stderr = %q, want %q", code, stderr.String(), message)
			}
			if tt.after != "" {
				requireFile(t, file, tt.after)
			}
		})
	}
	for option, message := range map[string]string{
		"--punch=":       "open punch file",
		"--load-tape=2=": "open tape file",
		"--save-tape=2=": "write tape file",
	} {
		missing := option + filepath.Join(t.TempDir(), "missing", "file")
		var stdout, stderr bytes.Buffer
		code := run([]string{"run", missing, testdata + "original/sum.deck"}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), message) {
			t.Fatalf("%s: exit = %d, stderr = %q", option, code, stderr.String())
		}
	}
}

func requireFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s = %q, error = %v, want %q", path, got, err, want)
	}
}

func TestRejectedDecks(t *testing.T) {
	tests := []struct {
		path, diagnostic, stdout string
	}{
		{"historical/symmetric.fragment", ":7:7: malformed source: unrecognized statement", ""},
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
