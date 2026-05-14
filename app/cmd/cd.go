package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type CdCmd struct{}

func NewCdCmd() *CdCmd {
	return &CdCmd{}
}

func (c *CdCmd) Run(params ...string) error {
	if len(params) == 0 {
		// TODO: move user to home directory
		return nil
	}

	path := params[0]
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	_, err = os.Stat(absPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Printf("cd: %s: No such file or directory\n", path)

			return nil
		}

		return err
	}

	if err := os.Chdir(absPath); err != nil {
		return err
	}

	return nil
}
