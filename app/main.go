package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/cmd"
)

func main() {
	cmdManager := cmd.NewCmdManager()

	for {
		fmt.Print("$ ")

		commandString, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		command, params, output, errorPath, err := cmdManager.ParseCommandString(commandString)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing input:", err)
			os.Exit(1)
		}

		err = cmdManager.RunCommand(command, output, errorPath, params)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error running command:", err)
			os.Exit(1)
		}
	}
}
