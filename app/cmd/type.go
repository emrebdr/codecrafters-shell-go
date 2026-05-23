package cmd

import (
	"fmt"
	"io"

	"github.com/codecrafters-io/shell-starter-go/app/libs"
)

type TypeCmd struct {
	cmdList map[string]bool
}

func NewTypeCmd(cmdList map[string]bool) *TypeCmd {
	return &TypeCmd{
		cmdList: cmdList,
	}
}

func (t *TypeCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	paramCmd := params[0]

	if val := t.searchInBuiltInCmd(paramCmd); val != "" {
		_, err := fmt.Fprintln(stdout, val)
		return err
	}

	if val := t.searchInExecutables(paramCmd); val != "" {
		_, err := fmt.Fprintln(stdout, val)
		return err
	}

	_, err := fmt.Fprintln(stderr, fmt.Errorf("%s: not found", paramCmd))
	return err
}

func (t *TypeCmd) searchInBuiltInCmd(cmd string) string {
	if val, ok := t.cmdList[cmd]; ok {
		if val == true {
			return fmt.Sprintf("%s is a shell builtin", cmd)
		}
	}

	return ""
}

func (t *TypeCmd) searchInExecutables(cmd string) string {
	path := libs.SearchInExecutables(cmd)

	if path != "" {
		return fmt.Sprintf("%s is %s", cmd, path)
	}

	return ""
}
