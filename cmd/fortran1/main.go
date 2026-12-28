package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"fortran1/internal/interpreter"
)

const usage = `usage: fortran1 run [options] <deck>
  --switch 1,3        put sense switches down
  --punch FILE        write punched cards to a file
  --load-tape N=FILE  fill tape unit N before the run
  --save-tape N=FILE  write tape unit N after the run`

func main() {
	// Let a closed stdout pipe report EPIPE through the ordinary I/O path.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	config := interpreter.Config{Data: stdin, Printer: stdout, Console: stderr}
	var files devices
	path, ok := parseArgs(args, &config, &files)
	if !ok {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := runFile(path, config, &files); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// parseArgs accepts options between the run command and the deck.
func parseArgs(args []string, config *interpreter.Config, files *devices) (path string, ok bool) {
	if len(args) == 0 || args[0] != "run" {
		return "", false
	}
	options := flag.NewFlagSet("run", flag.ContinueOnError)
	options.SetOutput(io.Discard)
	options.Func("switch", "sense switches that are down", func(list string) error {
		return lowerSwitches(list, &config.Switches)
	})
	options.StringVar(&files.punch, "punch", "", "file for punched cards")
	options.Func("load-tape", "tape unit and the file that fills it", func(value string) error {
		return addTape(&files.load, value)
	})
	options.Func("save-tape", "tape unit and the file that receives it", func(value string) error {
		return addTape(&files.save, value)
	})
	if err := options.Parse(args[1:]); err != nil || options.NArg() != 1 {
		return "", false
	}
	return options.Arg(0), true
}

// lowerSwitches reads a list such as 1,3. The other switches stay up.
func lowerSwitches(list string, down *[6]bool) error {
	for _, item := range strings.Split(list, ",") {
		number, err := strconv.Atoi(item)
		if err != nil || number < 1 || number > len(down) {
			return fmt.Errorf("invalid sense switch %q", item)
		}
		down[number-1] = true
	}
	return nil
}

func runFile(path string, config interpreter.Config, files *devices) error {
	if err := files.loadTapes(); err != nil {
		return err
	}
	config.Tapes = &files.tapes
	if files.punch != "" {
		config.Punch = files.openPunch
	}
	deck, err := os.Open(path)
	if err != nil {
		return hostFailure("open source deck", err)
	}
	runErr := interpreter.RunConfig(path, deck, config)
	deckErr := deck.Close()
	punchErr := files.closePunch()
	switch {
	case runErr != nil:
		return runErr
	case deckErr != nil:
		return hostFailure("close source deck", deckErr)
	case punchErr != nil:
		return punchErr
	}
	// A failed run leaves the tape files alone.
	return files.saveTapes()
}
