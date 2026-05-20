package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CdCmd struct{}

func NewCdCmd() *CdCmd {
	return &CdCmd{}
}

func (c *CdCmd) RunBackground(params ...string) (string, error) {
	return c.Run(params...)
}

func (c *CdCmd) Run(params ...string) (string, error) {
	if len(params) == 0 {
		// TODO: move user to home directory
		return "", nil
	}

	path := params[0]
	absPath, err := c.getAbsolutePath(path)
	if err != nil {
		return "", err
	}

	_, err = os.Stat(absPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("cd: %s: No such file or directory", path)
		}

		return "", err
	}

	if err := os.Chdir(absPath); err != nil {
		return "", err
	}

	return "", nil
}

func (c *CdCmd) getAbsolutePath(path string) (string, error) {
	if !strings.Contains(path, "~") {
		return filepath.Abs(path)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	index := strings.LastIndex(path, "~")
	if index == -1 {
		return homeDir, nil
	}

	after := path[index+1:]
	absPath := filepath.Join(homeDir, after)

	return absPath, nil
}
