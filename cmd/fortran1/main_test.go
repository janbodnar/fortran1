package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
		{"usage", nil, 2, usage},
		{"extra argument", []string{"run", badDeck, "extra"}, 2, usage},
		{"unknown option", []string{"run", "--unknown", badDeck}, 2, usage},
		{"switch zero", []string{"run", "--switch", "0", badDeck}, 2, usage},
		{"switch above range", []string{"run", "--switch", "1,7", badDeck}, 2, usage},
		{"switch not a number", []string{"run", "--switch", "1,", badDeck}, 2, usage},
		{"tape unit zero", []string{"run", "--load-tape", "0=x", badDeck}, 2, usage},
		{"tape unit above range", []string{"run", "--save-tape", "11=x", badDeck}, 2, usage},
		{"tape without file", []string{"run", "--save-tape", "3", badDeck}, 2, usage},
		{"tape unit twice", []string{"run", "--load-tape", "3=x", "--load-tape", "3=y", badDeck}, 2, usage},
		{"option after deck", []string{"run", badDeck, "--switch", "1"}, 2, usage},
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
