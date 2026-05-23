package main

import (
	"fmt"
	"os"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/cmd"
)

func main() {
	cmdManager := cmd.NewCmdManager()
	autoCompleter := cmdManager.PrepareAutoCompleter()

	rlConfig := &readline.Config{
		Prompt:          "$ ",
		InterruptPrompt: "^C",
		AutoComplete:    autoCompleter,
	}

	rl, err := readline.NewEx(rlConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing readline:", err)
		os.Exit(1)
	}
	autoCompleter.SetTerminal(rl.Terminal)

	for {
		commandString, err := rl.Readline()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		allCmds, err := cmdManager.Parse(commandString)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing input:", err)
			os.Exit(1)
		}

		err = cmdManager.Run(allCmds)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error running command:", err)
			os.Exit(1)
		}
	}
}
