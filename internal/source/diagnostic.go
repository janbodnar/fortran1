package source

import "fmt"

// Position identifies a physical byte column on a source card. Both indices
// are one-based.
type Position struct {
	File   string
	Card   int
	Column int
}

func (p Position) String() string {
	if p.File == "" {
		return fmt.Sprintf("%d:%d", p.Card, p.Column)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Card, p.Column)
}

type DiagnosticKind string

const (
	MalformedSource DiagnosticKind = "malformed source"
	Unsupported     DiagnosticKind = "unsupported feature"
	RuntimeFailure  DiagnosticKind = "runtime failure"
	HostIO          DiagnosticKind = "host I/O failure"
)

// Diagnostic keeps source failures distinct from host read or write failures.
type Diagnostic struct {
	Kind     DiagnosticKind
	Position Position
	Message  string
	Cause    error
}

func (d *Diagnostic) Error() string {
	message := string(d.Kind) + ": " + d.Message
	if d.Cause != nil {
		message += ": " + d.Cause.Error()
	}
	if d.Position.Card != 0 {
		return d.Position.String() + ": " + message
	}
	return message
}

func (d *Diagnostic) Unwrap() error { return d.Cause }

func malformed(at Position, message string) *Diagnostic {
	return &Diagnostic{Kind: MalformedSource, Position: at, Message: message}
}
