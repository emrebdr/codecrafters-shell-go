package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"slices"

	"github.com/codecrafters-io/shell-starter-go/app/libs"
	"github.com/google/shlex"
)

type Cmd interface {
	Run(params ...string) (string, error)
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

func (c *CmdManager) RunCommand(cmd string, output *os.File, params []string) error {
	switch CmdEnum(cmd) {
	case CmdExit:
		res, err := c.cmdMapping[CmdExit].Run(params...)
		if err != nil {
			return err
		}

		return c.writeOutput(res, output)

	case CmdEcho:
		res, err := c.cmdMapping[CmdEcho].Run(params...)
		if err != nil {
			return err
		}

		return c.writeOutput(res, output)

	case CmdType:
		res, err := c.cmdMapping[CmdType].Run(params...)
		if err != nil {
			return err
		}

		return c.writeOutput(res, output)

	case CmdPwd:
		res, err := c.cmdMapping[CmdPwd].Run(params...)
		if err != nil {
			return err
		}

		return c.writeOutput(res, output)

	case CmdCd:
		res, err := c.cmdMapping[CmdCd].Run(params...)
		if err != nil {
			return err
		}

		return c.writeOutput(res, output)

	default:
		return c.runExternalCommandIfExists(cmd, output, params)
	}
}

func (c *CmdManager) ParseCommandString(cmdString string) (string, []string, *os.File, error) {
	if len(cmdString) == 0 {
		return "", nil, nil, fmt.Errorf("invalid command string")
	}

	cmdParts, err := shlex.Split(cmdString)
	if err != nil {
		return "", nil, nil, fmt.Errorf("invalid command string with err: %w", err)
	}

	output, index := c.determineOutputPath(cmdParts)
	if index != -1 {
		cmdParts = cmdParts[:index]
	}

	return cmdParts[0], cmdParts[1:], output, nil
}

func (c *CmdManager) runExternalCommandIfExists(cmdString string, output *os.File, params []string) error {
	cmdPath := libs.SearchInExecutables(cmdString)
	if cmdPath == "" {
		fmt.Printf("%s: command not found\n", cmdString)
		return nil
	}

	cmd := exec.Command(cmdString, params...)
	cmd.Stdout = output
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil
	}

	return nil
}

func (c *CmdManager) determineOutputPath(cmdParts []string) (*os.File, int) {
	output := os.Stdout

	index := slices.Index(cmdParts, ">")
	if index == -1 {
		index = slices.Index(cmdParts, "1>")
	}

	if index != -1 {
		path := cmdParts[index+1]

		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return output, index
		}

		output = file
	}

	return output, index
}

func (c *CmdManager) writeOutput(res string, output *os.File) error {
	if res != "" {
		res = fmt.Sprintf("%s\n", res)
	}
	_, err := output.Write([]byte(res))

	return err
}
