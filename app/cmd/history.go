package cmd

import "io"

type HistoryCmd struct {
	commandList []*Command
}

func NewHistoryCmd(commandList []*Command) *HistoryCmd {
	return &HistoryCmd{
		commandList: commandList,
	}
}

func (h *HistoryCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	return nil
}
