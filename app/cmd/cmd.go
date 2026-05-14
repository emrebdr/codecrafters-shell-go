package cmd

import (
	"fmt"
	"strings"
)

type Cmd interface {
	Run(params ...string) error
}

type CmdType string

const (
	CmdExit CmdType = "exit"
	CmdEcho CmdType = "echo"
)

type CmdManager struct{}

func NewCmdManager() *CmdManager {
	return &CmdManager{}
}

func (c *CmdManager) RunCommand(cmd string, params []string) error {
	switch CmdType(cmd) {
	case CmdExit:
		exitCmd := NewExitCmd()
		return exitCmd.Run(params...)

	case CmdEcho:
		echoCmd := NewEchoCmd()
		return echoCmd.Run(params...)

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
