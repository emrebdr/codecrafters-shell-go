package cmd

import (
	"fmt"
	"io"
	"strings"
)

type EchoCmd struct{}

func NewEchoCmd() *EchoCmd {
	return &EchoCmd{}
}

func (e *EchoCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	_, err := fmt.Fprintln(stdout, strings.Join(params, " "))
	return err
}
