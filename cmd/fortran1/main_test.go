package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSummationCLI(t *testing.T) {
	want, err := os.ReadFile("../../testdata/original/sum.stdout")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", "../../testdata/original/sum.deck"}, strings.NewReader(""), &stdout, &stderr)
	if status != 0 || stderr.Len() != 0 || !bytes.Equal(stdout.Bytes(), want) {
		t.Fatalf("status = %d, stdout = %q, stderr = %q, want status 0, %q, empty stderr",
			status, stdout.Bytes(), stderr.Bytes(), want)
	}
}

func TestCLIErrors(t *testing.T) {
	dir := t.TempDir()
	badDeck := filepath.Join(dir, "bad.deck")
	if err := os.WriteFile(badDeck, []byte("      I=1/0\n      STOP\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		status  int
		message string
	}{
		{"usage", nil, 2, "usage: fortran1 run <deck>"},
		{"extra argument", []string{"run", badDeck, "extra"}, 2, "usage: fortran1 run <deck>"},
		{"missing deck", []string{"run", filepath.Join(dir, "missing.deck")}, 1, "host I/O failure: open source deck"},
		{"runtime error", []string{"run", badDeck}, 1, badDeck + ":1:10: runtime failure: division by zero"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			status := run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if status != tt.status || stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.message) {
				t.Fatalf("status = %d, stdout = %q, stderr = %q", status, stdout.Bytes(), stderr.Bytes())
			}
		})
	}
}

func TestFormattedCLI(t *testing.T) {
	const prefix = "../../testdata/original/formatted"
	cardData, err := os.ReadFile(prefix + ".data")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(prefix + ".stdout")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", prefix + ".deck"}, bytes.NewReader(cardData), &stdout, &stderr)
	if status != 0 || stderr.Len() != 0 || !bytes.Equal(stdout.Bytes(), want) {
		t.Fatalf("status = %d, stdout = %q, stderr = %q, want status 0, %q, empty stderr",
			status, stdout.Bytes(), stderr.Bytes(), want)
	}
}

func TestStatementFunctionCLI(t *testing.T) {
	const prefix = "../../testdata/adapted/gxxf"
	want, err := os.ReadFile(prefix + ".stdout")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", prefix + ".deck"}, strings.NewReader(""), &stdout, &stderr)
	if status != 0 || stderr.Len() != 0 || !bytes.Equal(stdout.Bytes(), want) {
		t.Fatalf("status = %d, stdout = %q, stderr = %q, want status 0, %q, empty stderr",
			status, stdout.Bytes(), stderr.Bytes(), want)
	}
}
