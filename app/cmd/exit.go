package cmd

import (
	"io"
	"os"
)

type ExitCmd struct{}

func NewExitCmd() *ExitCmd {
	return &ExitCmd{}
}

func (e *ExitCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	os.Exit(0)

	return nil
}
