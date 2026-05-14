package cmd

import "fmt"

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

	if _, ok := t.cmdList[paramCmd]; !ok {
		fmt.Printf("%s: not found\n", paramCmd)

		return nil
	}

	if t.cmdList[paramCmd] == false {
		fmt.Printf("%s: not found\n", paramCmd)

		return nil
	}

	fmt.Printf("%s is a shell builtin\n", paramCmd)

	return nil
}
