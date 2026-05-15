package cmd

import (
	"strings"
)

type EchoCmd struct{}

func NewEchoCmd() *EchoCmd {
	return &EchoCmd{}
}

func (e *EchoCmd) Run(params ...string) (string, error) {
	result := strings.Join(params, " ")

	return result, nil
}
