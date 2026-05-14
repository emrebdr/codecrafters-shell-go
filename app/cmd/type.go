package cmd

import (
	"fmt"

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

func (t *TypeCmd) Run(params ...string) error {
	// TODO: check params is valid or not!
	paramCmd := params[0]

	if val := t.searchInBuiltInCmd(paramCmd); val != "" {
		fmt.Println(val)
		return nil
	}

	if val := t.searchInExecutables(paramCmd); val != "" {
		fmt.Println(val)
		return nil
	}

	fmt.Printf("%s: not found\n", paramCmd)

	return nil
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
