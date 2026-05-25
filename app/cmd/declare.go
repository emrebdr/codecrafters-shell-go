package cmd

import "io"

type DeclareCmd struct{}

func NewDeclareCmd() *DeclareCmd {
	return &DeclareCmd{}
}

func (d *DeclareCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	return nil
}
