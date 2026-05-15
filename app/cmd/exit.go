package cmd

import "os"

type ExitCmd struct{}

func NewExitCmd() *ExitCmd {
	return &ExitCmd{}
}

func (e *ExitCmd) Run(params ...string) (string, error) {
	os.Exit(0)

	return "", nil
}
