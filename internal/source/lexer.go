package source

import (
	"fmt"
	"strconv"
)

type TokenKind uint8

const (
	Letters TokenKind = iota
	Digits
	Punctuation
	Hollerith
)

// Token is a run of letters or digits, one punctuation byte, or a full
// Hollerith field (count, H and payload). Offset indexes Statement.Text and
// Statement.Positions. The parser determines keyword and name boundaries.
type Token struct {
	Kind   TokenKind
	Offset int
	Text   string
}

func lex(raw cardStatement) (Statement, error) {
	stmt := Statement{Label: raw.label}
	text := make([]byte, 0, len(raw.text))
	var inFormat, fieldStart bool
	for i := skipBlanks(raw.text, 0); i < len(raw.text); {
		start := len(text)
		char := raw.text[i]
		kind := lexicalKind(char)
		switch {
		case !sourceCharacter(char):
			return Statement{}, malformed(raw.positions[i], fmt.Sprintf("invalid source character %q", char))
		case char == '$':
			return Statement{}, malformed(raw.positions[i], "$ is only permitted in FORMAT Hollerith text")
		}

		text = append(text, char)
		stmt.Positions = append(stmt.Positions, raw.positions[i])
		i = skipBlanks(raw.text, i+1)
		if kind != Punctuation {
			for i < len(raw.text) && lexicalKind(raw.text[i]) == kind {
				text = append(text, raw.text[i])
				stmt.Positions = append(stmt.Positions, raw.positions[i])
				i = skipBlanks(raw.text, i+1)
			}
		}
		if inFormat && fieldStart && kind == Digits && i < len(raw.text) && raw.text[i] == 'H' {
			count, err := strconv.Atoi(string(text[start:]))
			if err != nil || count > len(raw.text)-i-1 {
				return Statement{}, malformed(raw.positions[i], "Hollerith count exceeds remaining statement columns")
			}
			end := i + 1 + count
			for j := i + 1; j < end; j++ {
				if !sourceCharacter(raw.text[j]) {
					return Statement{}, malformed(raw.positions[j], fmt.Sprintf("invalid Hollerith character %q", raw.text[j]))
				}
			}
			text = append(text, raw.text[i:end]...)
			stmt.Positions = append(stmt.Positions, raw.positions[i:end]...)
			kind = Hollerith
			i = skipBlanks(raw.text, end)
		}
		stmt.Tokens = append(stmt.Tokens, Token{Kind: kind, Offset: start})
		if len(stmt.Tokens) == 2 && string(text) == "FORMAT(" {
			inFormat = true
		}
		// In the original notation, a descriptor may immediately follow
		// a Hollerith field, with no separating comma.
		fieldStart = kind == Hollerith || (kind == Letters && char == 'P' && len(text)-start == 1) ||
			(kind == Punctuation && (char == '(' || char == ',' || char == '/'))
	}
	if len(text) == 0 {
		return Statement{}, malformed(raw.positions[0], "missing statement text")
	}
	stmt.Text = string(text)
	for i := range stmt.Tokens {
		end := len(text)
		if i+1 < len(stmt.Tokens) {
			end = stmt.Tokens[i+1].Offset
		}
		stmt.Tokens[i].Text = stmt.Text[stmt.Tokens[i].Offset:end]
	}
	return stmt, nil
}

func skipBlanks(text []byte, i int) int {
	for i < len(text) && text[i] == ' ' {
		i++
	}
	return i
}

func lexicalKind(char byte) TokenKind {
	switch {
	case isLetter(char):
		return Letters
	case isDigit(char):
		return Digits
	default:
		return Punctuation
	}
}
