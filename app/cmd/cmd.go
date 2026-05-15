package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/libs"
	"github.com/google/shlex"
)

type Cmd interface {
	Run(params ...string) error
}

type CmdEnum string

const (
	CmdExit CmdEnum = "exit"
	CmdEcho CmdEnum = "echo"
	CmdType CmdEnum = "type"
	CmdPwd  CmdEnum = "pwd"
	CmdCd   CmdEnum = "cd"
)

type CmdManager struct {
	cmdMapping map[CmdEnum]Cmd
	cmdList    map[string]bool
}

func NewCmdManager() *CmdManager {
	manager := &CmdManager{
		cmdList: map[string]bool{
			string(CmdExit): true,
			string(CmdEcho): true,
			string(CmdType): true,
			string(CmdPwd):  true,
			string(CmdCd):   true,
		},
	}

	manager.cmdMapping = map[CmdEnum]Cmd{
		CmdExit: NewExitCmd(),
		CmdEcho: NewEchoCmd(),
		CmdType: NewTypeCmd(manager.cmdList),
		CmdPwd:  NewPwdCmd(),
		CmdCd:   NewCdCmd(),
	}

	return manager
}

func (c *CmdManager) RunCommand(cmd string, params []string) error {
	switch CmdEnum(cmd) {
	case CmdExit:
		return c.cmdMapping[CmdExit].Run(params...)

	case CmdEcho:
		return c.cmdMapping[CmdEcho].Run(params...)

	case CmdType:
		return c.cmdMapping[CmdType].Run(params...)

	case CmdPwd:
		return c.cmdMapping[CmdPwd].Run(params...)

	case CmdCd:
		return c.cmdMapping[CmdCd].Run(params...)

	default:
		return c.runExternalCommandIfExists(cmd, params)
	}
}

func (c *CmdManager) ParseCommandString(cmdString string) (string, []string, error) {
	if len(cmdString) == 0 {
		return "", nil, fmt.Errorf("invalid command string")
	}

	cmdParts, err := shlex.Split(cmdString)
	if err != nil {
		return "", nil, fmt.Errorf("invalid command string with err: %w", err)
	}

	return cmdParts[0], cmdParts[1:], nil
}

func (c *CmdManager) runExternalCommandIfExists(cmdString string, params []string) error {
	cmdPath := libs.SearchInExecutables(cmdString)
	if cmdPath == "" {
		fmt.Printf("%s: command not found\n", cmdString)
		return nil
	}

	cmd := exec.Command(cmdString, params...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}
