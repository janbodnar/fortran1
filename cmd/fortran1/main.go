package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"fortran1/internal/interpreter"
	"fortran1/internal/source"
)

func main() {
	// Let a closed stdout pipe report EPIPE through the ordinary I/O path.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "run" {
		fmt.Fprintln(stderr, "usage: fortran1 run <deck>")
		return 2
	}
	if err := runFile(args[1], stdin, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runFile(path string, stdin io.Reader, stdout io.Writer) error {
	deck, err := os.Open(path)
	if err != nil {
		return &source.Diagnostic{Kind: source.HostIO, Message: "open source deck", Cause: err}
	}
	runErr := interpreter.RunWithData(path, deck, stdin, stdout)
	closeErr := deck.Close()
	if runErr != nil {
		return runErr
	}
	if closeErr != nil {
		return &source.Diagnostic{Kind: source.HostIO, Message: "close source deck", Cause: closeErr}
	}
	return nil
}
