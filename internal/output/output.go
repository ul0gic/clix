package output

import (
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
	return nil
}

func (r *renderer) Error(err error) {}

func Confirm(prompt string, assumeYes bool, in *os.File) (bool, error) {
	return assumeYes, nil
}
