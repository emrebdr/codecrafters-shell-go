package cmd

import (
	"os"
)

type PwdCmd struct{}

func NewPwdCmd() *PwdCmd {
	return &PwdCmd{}
}

func (p *PwdCmd) RunBackground(params ...string) (string, error) {
	return p.Run(params...)
}

func (p *PwdCmd) Run(params ...string) (string, error) {
	path, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return path, nil

}
