package cmd

import "os"

type ExitCmd struct{}

func NewExitCmd() *ExitCmd {
	return &ExitCmd{}
}

func (e *ExitCmd) RunBackground(params ...string) (string, error) {
	return e.Run(params...)
}

func (e *ExitCmd) Run(params ...string) (string, error) {
	os.Exit(0)

	return "", nil
}
