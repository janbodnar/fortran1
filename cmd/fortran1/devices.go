package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"fortran1/internal/interpreter"
	"fortran1/internal/source"
)

// devices names the host files that stand in for the punch and the tapes.
type devices struct {
	punch      string
	load, save []tapeFile
	tapes      interpreter.Tapes
	punched    *os.File
}

type tapeFile struct {
	unit int
	path string
}

// addTape reads an option value such as 3=records.txt.
func addTape(files *[]tapeFile, value string) error {
	number, path, _ := strings.Cut(value, "=")
	unit, err := strconv.Atoi(number)
	if err != nil || unit < 1 || unit > len(interpreter.Tapes{}) || path == "" {
		return fmt.Errorf("invalid tape file %q", value)
	}
	for _, file := range *files {
		if file.unit == unit {
			return fmt.Errorf("tape unit %d is named twice", unit)
		}
	}
	*files = append(*files, tapeFile{unit: unit, path: path})
	return nil
}

func (d *devices) loadTapes() error {
	for _, tape := range d.load {
		file, err := os.Open(tape.path)
		if err != nil {
			return hostFailure("open tape file", err)
		}
		err = d.tapes[tape.unit-1].Load(tape.path, file)
		file.Close() // read-only, so a close error loses nothing
		if err != nil {
			return err
		}
	}
	return nil
}

// openPunch runs after the source checks, so a rejected deck leaves an
// existing file alone.
func (d *devices) openPunch() (io.Writer, error) {
	file, err := os.Create(d.punch)
	if err != nil {
		return nil, hostFailure("open punch file", err)
	}
	d.punched = file
	return file, nil
}

func (d *devices) closePunch() error {
	if d.punched == nil {
		return nil
	}
	if err := d.punched.Close(); err != nil {
		return hostFailure("close punch file", err)
	}
	return nil
}

func (d *devices) saveTapes() error {
	for _, tape := range d.save {
		file, err := os.Create(tape.path)
		if err != nil {
			return hostFailure("open tape file", err)
		}
		err = d.tapes[tape.unit-1].Save(file)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return hostFailure("write tape file", err)
		}
	}
	return nil
}

func hostFailure(message string, cause error) error {
	return &source.Diagnostic{Kind: source.HostIO, Message: message, Cause: cause}
}
