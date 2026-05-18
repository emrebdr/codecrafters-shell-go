package cmd

import (
	"fmt"
)

type CompleteCmd struct {
	completions map[string]string
}

func NewCompleteCmd() *CompleteCmd {
	return &CompleteCmd{
		completions: make(map[string]string),
	}
}

func (c *CompleteCmd) Run(params ...string) (string, error) {
	if len(params) >= 2 && params[0] == "-p" {
		command := params[1]

		return fmt.Sprintf("complete: %s: no completion specification", command), nil
	}

	return "", nil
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
