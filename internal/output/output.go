package output

import (
	"errors"
	"fmt"
	"io"
	"os"
)

type Format int

const (
	FormatLine Format = iota
	FormatJSON
)

type Renderer interface {
	Result(line string, raw []byte) error
	Error(err error)
}

type detailer interface {
	Detail() string
}

type renderer struct {
	format  Format
	quiet   bool
	verbose bool
	stdout  io.Writer
	stderr  io.Writer
}

func New(f Format, quiet, verbose bool, stdout, stderr io.Writer) Renderer {
	return &renderer{format: f, quiet: quiet, verbose: verbose, stdout: stdout, stderr: stderr}
}

func (r *renderer) Result(line string, raw []byte) error {
	if r.format == FormatJSON {
		if _, err := r.stdout.Write(raw); err != nil {
			return fmt.Errorf("writing json result: %w", err)
		}
		return nil
	}
	if r.quiet {
		return nil
	}
	if _, err := fmt.Fprintln(r.stdout, line); err != nil {
		return fmt.Errorf("writing result: %w", err)
	}
	return nil
}

func (r *renderer) Error(err error) {
	if err == nil {
		return
	}
	fmt.Fprintf(r.stderr, "error: %s\n", err)
	if !r.verbose {
		return
	}
	var d detailer
	if errors.As(err, &d) {
		if detail := d.Detail(); detail != "" {
			fmt.Fprintf(r.stderr, "%s\n", detail)
		}
	}
}

func Confirm(prompt string, assumeYes bool, in *os.File) (bool, error) {
	return confirmCore(prompt, assumeYes, isTerminal(in), in, os.Stderr)
}
