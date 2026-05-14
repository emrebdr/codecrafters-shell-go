package cmd

import (
	"fmt"
	"strings"
)

type CMD string

type CmdManager struct{}

func NewCmdManager() *CmdManager {
	return &CmdManager{}
}

func (c *CmdManager) RunCommand(cmd string, params []string) error {
	switch CMD(cmd) {
	default:
		fmt.Printf("%s: command not found\n", cmd)
		return nil
	}
}

func (c *CmdManager) ParseCommandString(cmdString string) (string, []string, error) {
	if len(cmdString) == 0 {
		return "", nil, fmt.Errorf("invalid command string")
	}

	cmdString = strings.TrimSpace(cmdString)
	cmdParts := strings.Split(cmdString, " ")

	return cmdParts[0], cmdParts[1:], nil
}
