package completer

import "github.com/chzyer/readline"

type CustomAutoCompleter struct {
	autoCompleter readline.AutoCompleter
	terminal      *readline.Terminal
}

func NewCustomAutoCompleter(autoCompleter readline.AutoCompleter) *CustomAutoCompleter {
	return &CustomAutoCompleter{
		autoCompleter: autoCompleter,
	}
}

func (c *CustomAutoCompleter) Do(line []rune, pos int) ([][]rune, int) {
	newLine, length := c.autoCompleter.Do(line, pos)
	if newLine == nil && length == 0 {
		c.terminal.Bell()
	}

	return newLine, length
}

func (c *CustomAutoCompleter) SetTerminal(terminal *readline.Terminal) {
	c.terminal = terminal
}
