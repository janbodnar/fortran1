// Package source reads physical FORTRAN I cards and lexes logical statements.
package source

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	labelEnd         = 5
	textStart        = 6
	textEnd          = 72
	cardWidth        = 80
	maxContinuations = 9
)

type Label struct {
	Value    int
	Position Position
}

// Statement holds normalized text and its physical source map. Positions[i]
// is the original card column of Text[i], including spaces in Hollerith text.
type Statement struct {
	Label     *Label
	Text      string
	Positions []Position
	Tokens    []Token
}

type cardStatement struct {
	label     *Label
	text      []byte
	positions []Position
}

// ReadDeck consumes the source stream and returns its statements in card order.
// On failure it returns a Diagnostic and no statements.
func ReadDeck(name string, input io.Reader) ([]Statement, error) {
	reader := bufio.NewReader(input)
	var statements []Statement
	var pending cardStatement
	for card := 1; ; card++ {
		line, readErr := reader.ReadSlice('\n')
		at := Position{File: name, Card: card, Column: 1}
		if errors.Is(readErr, bufio.ErrBufferFull) {
			return nil, longCard(at)
		}
		if readErr != nil && readErr != io.EOF {
			return nil, &Diagnostic{Kind: HostIO, Position: at, Message: "read source deck", Cause: readErr}
		}

		if len(line) > 0 {
			done, err := pending.addCard(at, line)
			if err != nil {
				return nil, err
			}
			if done != nil {
				statements = append(statements, *done)
			}
		}
		if readErr == io.EOF {
			break
		}
	}
	if len(pending.text) > 0 {
		stmt, err := lex(pending)
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)
	}
	return statements, nil
}

func longCard(at Position) error {
	at.Column = cardWidth + 1
	return malformed(at, "card exceeds 80 columns")
}

func (s *cardStatement) addCard(at Position, line []byte) (*Statement, error) {
	if line[len(line)-1] == '\n' {
		line = bytes.TrimSuffix(line[:len(line)-1], []byte{'\r'})
	}
	if len(line) > cardWidth {
		return nil, longCard(at)
	}
	var columns [textEnd]byte
	for i := range columns {
		columns[i] = ' '
	}
	copy(columns[:], line)

	for i, char := range line {
		at.Column = i + 1
		switch {
		case char == '\t':
			return nil, malformed(at, "tab in card")
		case char < ' ' || char > '~':
			return nil, malformed(at, "card requires printable ASCII")
		}
	}
	if columns[0] == 'C' || len(bytes.TrimSpace(columns[:])) == 0 {
		return nil, nil
	}

	mark := columns[labelEnd]
	var done *Statement
	if mark == ' ' || mark == '0' {
		if len(s.text) > 0 {
			stmt, err := lex(*s)
			if err != nil {
				return nil, err
			}
			done = &stmt
		}
		label, err := readLabel(at, columns[:labelEnd])
		if err != nil {
			return nil, err
		}
		*s = cardStatement{label: label}
	} else {
		for i, char := range columns[:labelEnd] {
			if char != ' ' {
				at.Column = i + 1
				return nil, malformed(at, "label on continuation card")
			}
		}
		at.Column = textStart
		switch {
		case !sourceCharacter(mark):
			return nil, malformed(at, fmt.Sprintf("invalid continuation character %q", mark))
		case mark == '$':
			return nil, malformed(at, "$ is only permitted in FORMAT Hollerith text")
		case len(s.text) == 0:
			return nil, malformed(at, "orphan continuation card")
		case len(s.text)/(textEnd-textStart) > maxContinuations:
			return nil, malformed(at, "more than nine continuations")
		}
	}

	for i := textStart; i < textEnd; i++ {
		at.Column = i + 1
		s.text = append(s.text, columns[i])
		s.positions = append(s.positions, at)
	}
	return done, nil
}

func readLabel(at Position, field []byte) (*Label, error) {
	var label Label
	for i, char := range field {
		if char == ' ' {
			continue
		}
		at.Column = i + 1
		if !isDigit(char) {
			return nil, malformed(at, "statement label must contain only decimal digits and blanks")
		}
		if label.Position.Card == 0 {
			label.Position = at
		}
		label.Value = label.Value*10 + int(char-'0')
	}
	if label.Position.Card == 0 {
		return nil, nil
	}
	if label.Value > 32767 {
		return nil, malformed(label.Position, "statement label exceeds 32767")
	}
	return &label, nil
}

func sourceCharacter(char byte) bool {
	return isLetter(char) || isDigit(char) || strings.ContainsRune(" .()+-*/=,$", rune(char))
}

func isLetter(char byte) bool { return 'A' <= char && char <= 'Z' }
func isDigit(char byte) bool  { return '0' <= char && char <= '9' }
