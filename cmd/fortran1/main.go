package main

import (
	"flag"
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
	path, ok := parseArgs(args)
	if !ok {
		fmt.Fprintln(stderr, "usage: fortran1 run <deck>")
		return 2
	}
	config := interpreter.Config{Data: stdin, Printer: stdout, Console: stderr}
	if err := runFile(path, config); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// parseArgs accepts options between the run command and the deck.
func parseArgs(args []string) (path string, ok bool) {
	if len(args) == 0 || args[0] != "run" {
		return "", false
	}
	options := flag.NewFlagSet("run", flag.ContinueOnError)
	options.SetOutput(io.Discard)
	if err := options.Parse(args[1:]); err != nil || options.NArg() != 1 {
		return "", false
	}
	return options.Arg(0), true
}

func runFile(path string, config interpreter.Config) error {
	deck, err := os.Open(path)
	if err != nil {
		return &source.Diagnostic{Kind: source.HostIO, Message: "open source deck", Cause: err}
	}
	runErr := interpreter.RunConfig(path, deck, config)
	closeErr := deck.Close()
	if runErr != nil {
		return runErr
	}
	if closeErr != nil {
		return &source.Diagnostic{Kind: source.HostIO, Message: "close source deck", Cause: closeErr}
	}
	return nil
}
