package cmd

import (
	"fmt"
	"io"
	"strconv"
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

	startPoint := 0

	if len(params) > 0 {
		if num, err := strconv.Atoi(params[0]); err == nil {
			startPoint = len(*h.commandList) - num
		}
	}

	for i := startPoint; i < len(*h.commandList); i++ {
		command := (*h.commandList)[i]
		allParts := []string{command.Cmd}
		allParts = append(allParts, command.Params...)
		result += fmt.Sprintf("%d %s\n", i+1, strings.Join(allParts, " "))
	}

	if result != "" {
		_, err := fmt.Fprintf(stdout, result)
		return err
	}

	return nil
}
