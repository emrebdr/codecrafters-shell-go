package cmd

import (
	"fmt"
	"io"
	"os"
)

type PwdCmd struct{}

func NewPwdCmd() *PwdCmd {
	return &PwdCmd{}
}

func (p *PwdCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	path, err := os.Getwd()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(stdout, path)
	return err
}
