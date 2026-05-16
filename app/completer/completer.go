package completer

import (
	"fmt"
	"sort"

	"github.com/chzyer/readline"
)

type CustomAutoCompleter struct {
	autoCompleter readline.AutoCompleter
	terminal      *readline.Terminal

	lastInput     string
	tabPressCount int
}

func NewCustomAutoCompleter(autoCompleter readline.AutoCompleter) *CustomAutoCompleter {
	return &CustomAutoCompleter{
		autoCompleter: autoCompleter,
	}
}

func (c *CustomAutoCompleter) Do(line []rune, pos int) ([][]rune, int) {
	input := string(line[:pos])

	if input != c.lastInput {
		c.tabPressCount = 0
		c.lastInput = input
	}

	results, offset := c.autoCompleter.Do(line, pos)

	if len(results) == 0 {
		c.terminal.Bell()
		c.tabPressCount = 0

		return nil, 0
	}

	if len(results) == 1 {
		c.tabPressCount = 0

		return results, offset
	}

	c.tabPressCount += 1

	if c.tabPressCount == 1 {
		c.terminal.Bell()

		return nil, 0
	}

	fmt.Println()

	var matches []string
	for _, r := range results {
		matches = append(matches, input+string(r))
	}

	sort.Strings(matches)

	for _, m := range matches {
		fmt.Printf("%s  ", m)
	}

	fmt.Printf("\n$ %s", input)

	c.tabPressCount = 0

	return nil, 0
}

func (c *CustomAutoCompleter) SetTerminal(terminal *readline.Terminal) {
	c.terminal = terminal
}
