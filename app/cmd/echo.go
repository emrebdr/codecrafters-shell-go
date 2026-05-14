package cmd

import (
	"fmt"
	"strings"
)

type EchoCmd struct{}

func NewEchoCmd() *EchoCmd {
	return &EchoCmd{}
}

func (e *EchoCmd) Run(params ...string) error {
	result := strings.Join(params, " ")
	fmt.Println(result)

	return nil
}
