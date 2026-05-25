package cmd

import (
	"fmt"
	"io"
)

type DeclareCmd struct {
	variables map[string]string
}

func NewDeclareCmd() *DeclareCmd {
	return &DeclareCmd{
		variables: make(map[string]string),
	}
}

func (d *DeclareCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("invalid declare command usage.")
	}

	switch params[0] {
	case "-p":
		msg, err := d.printVariable(params[1])
		if err != nil {
			_, err = fmt.Fprintln(stderr, err.Error())
			return err
		}

		_, err = fmt.Fprintln(stdout, msg)
		return err
	}

	return nil
}

func (d *DeclareCmd) printVariable(variable string) (string, error) {
	if _, ok := d.variables[variable]; !ok {
		return "", fmt.Errorf("declare: %s: not found", variable)
	}

	return "", nil
}
