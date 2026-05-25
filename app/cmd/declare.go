package cmd

import (
	"fmt"
	"io"
	"strings"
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
	default:
		return d.storeVariable(params[0])
	}
}

func (d *DeclareCmd) printVariable(key string) (string, error) {
	if _, ok := d.variables[key]; !ok {
		return "", fmt.Errorf("declare: %s: not found", key)
	}

	msg := fmt.Sprintf("declare -- %s=\"%s\"", key, d.variables[key])
	return msg, nil
}

func (d *DeclareCmd) storeVariable(variable string) error {
	if strings.Contains(variable, "=") {
		parts := strings.Split(variable, "=")

		for i := 0; i < len(parts); i += 2 {
			key := parts[i]
			value := parts[i+1]

			d.variables[key] = value
		}
	}

	return nil
}
