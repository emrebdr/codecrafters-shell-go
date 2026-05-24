package cmd

import (
	"fmt"
	"io"
	"strings"
)

type HistoryCmd struct {
	commandList *[]*Command
}

func NewHistoryCmd(commandList *[]*Command) *HistoryCmd {
	return &HistoryCmd{
		commandList: commandList,
	}
}

func (h *HistoryCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	result := ""

	for index, command := range *h.commandList {
		allParts := []string{command.Cmd}
		allParts = append(allParts, command.Params...)
		result += fmt.Sprintf("%d %s\n", index+1, strings.Join(allParts, " "))
	}

	if result != "" {
		_, err := fmt.Fprintf(stdout, result)
		return err
	}

	return nil
}
