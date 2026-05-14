package cmd

import (
	"fmt"
	"os"
)

type PwdCmd struct{}

func NewPwdCmd() *PwdCmd {
	return &PwdCmd{}
}

func (p *PwdCmd) Run(params ...string) error {
	path, err := os.Getwd()
	if err != nil {
		return err
	}
	fmt.Println(path)

	return nil
}
