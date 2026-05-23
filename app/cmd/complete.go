package cmd

import (
	"fmt"
	"io"
)

type CompleteCmd struct {
	completions map[string]string
}

func NewCompleteCmd() *CompleteCmd {
	return &CompleteCmd{
		completions: make(map[string]string),
	}
}

func (c *CompleteCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	if len(params) >= 2 {
		switch params[0] {
		case "-p":
			res, err := c.printCmd(params...)
			if err != nil {
				return err
			}

			if res != "" {
				_, err = fmt.Fprintln(stdout, res)
				return err
			}

			return nil
		case "-C":
			res, err := c.completeCmd(params...)
			if err != nil {
				return err
			}

			if res != "" {
				_, err = fmt.Fprintln(stdout, res)
				return err
			}

			return nil
		case "-r":
			res, err := c.removeCompletion(params...)
			if err != nil {
				return err
			}

			if res != "" {
				_, err = fmt.Fprintln(stdout, res)
				return err
			}

			return nil
		default:
			return nil
		}
	}

	return nil
}

func (c *CompleteCmd) GetCompletions() map[string]string {
	return c.completions
}

func (c *CompleteCmd) completeCmd(params ...string) (string, error) {
	if len(params) != 3 {
		return "", fmt.Errorf("invalid complete command usage")
	}

	path, cmd := params[1], params[2]
	c.completions[cmd] = path

	return "", nil
}

func (c *CompleteCmd) printCmd(params ...string) (string, error) {
	command := params[1]

	if path, ok := c.completions[command]; ok {
		return fmt.Sprintf("complete -C '%s' %s", path, command), nil
	}

	return fmt.Sprintf("complete: %s: no completion specification", command), nil
}

func (c *CompleteCmd) removeCompletion(params ...string) (string, error) {
	if len(params) < 2 {
		return "", fmt.Errorf("complete: missing command for -r")
	}

	for _, cmd := range params[1:] {
		delete(c.completions, cmd)
	}

	return "", nil
}
