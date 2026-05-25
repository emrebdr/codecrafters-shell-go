package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type HistoryCmd struct {
	commandList *[]*Command
	lastAppend  int
}

func NewHistoryCmd(commandList *[]*Command) *HistoryCmd {
	return &HistoryCmd{
		commandList: commandList,
		lastAppend:  0,
	}
}

func (h *HistoryCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	result := ""
	startPoint := 0

	if len(params) > 0 {
		if params[0] == "-r" {
			return loadHistoryFile(params[1], h.commandList)
		}

		if params[0] == "-w" {
			return h.writeHistoryToFile(params[1])
		}

		if params[0] == "-a" {
			return appendHistoryToFile(params[1], h.commandList, &h.lastAppend)
		}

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

func loadHistoryFile(path string, cmdList *[]*Command) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		commands, err := Parse(scanner.Text())
		if err != nil {
			continue
		}

		*cmdList = append(*cmdList, commands...)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func (h *HistoryCmd) writeHistoryToFile(path string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	for _, cmd := range *h.commandList {
		allParts := []string{cmd.Cmd}
		allParts = append(allParts, cmd.Params...)
		line := fmt.Sprintf("%s\n", strings.Join(allParts, " "))
		file.Write([]byte(line))
	}

	return nil
}

func appendHistoryToFile(path string, cmdList *[]*Command, lastAppend *int) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	for _, cmd := range (*cmdList)[*lastAppend:] {
		allParts := []string{cmd.Cmd}
		allParts = append(allParts, cmd.Params...)
		line := fmt.Sprintf("%s\n", strings.Join(allParts, " "))
		file.Write([]byte(line))
	}

	*lastAppend = len(*cmdList)

	return nil
}
