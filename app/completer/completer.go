package completer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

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

	parts := strings.Split(input, " ")
	if len(parts) > 1 {
		lastParam := parts[len(parts)-1]

		return c.parameterCompletion(input, lastParam)
	}

	return c.commandCompletion(line, pos)
}

func (c *CustomAutoCompleter) SetTerminal(terminal *readline.Terminal) {
	c.terminal = terminal
}

func (c *CustomAutoCompleter) commandCompletion(line []rune, pos int) ([][]rune, int) {
	input := string(line[:pos])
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

	var matches []string
	for _, r := range results {
		matches = append(matches, input+string(r))
	}

	lcp := c.findLongestCommonPrefix(matches)
	if len(lcp) > len(input) {
		suffix := lcp[len(input):]

		return [][]rune{[]rune(suffix)}, 0
	}

	c.tabPressCount += 1
	if c.tabPressCount == 1 {
		c.terminal.Bell()

		return nil, 0
	}

	fmt.Println()
	sort.Strings(matches)

	for _, m := range matches {
		fmt.Printf("%s  ", m)
	}

	c.tabPressCount = 0
	fmt.Printf("\n$ %s", input)

	return nil, 0
}

func (c *CustomAutoCompleter) parameterCompletion(input, param string) ([][]rune, int) {
	path := param

	if fi, err := os.Stat(param); err == nil && fi.IsDir() {
		path = param
	} else {
		path = filepath.Dir(param)
	}

	base := filepath.Base(param)
	if param == "" {
		base = ""
	} else if param[len(param)-1] == '/' {
		base = ""
	}

	stat, err := os.Stat(param)
	if err == nil && stat.IsDir() && input[len(input)-1] != '/' {
		suffix := "/"

		return [][]rune{[]rune(suffix)}, 0
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, 0
	}

	var matches []os.DirEntry
	var matchesStr []string
	var matchMapping map[string]os.DirEntry = map[string]os.DirEntry{}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), base) {
			matches = append(matches, entry)
			matchesStr = append(matchesStr, entry.Name())
			matchMapping[entry.Name()] = entry
		}
	}

	if len(matches) == 0 {
		c.terminal.Bell()
		return nil, 0
	}

	if len(matches) == 1 {
		c.tabPressCount = 0

		match := matches[0]
		suffix := fmt.Sprintf("%s", match.Name()[len(base):])

		if match.IsDir() {
			suffix += "/"
		} else {
			suffix += " "
		}

		return [][]rune{[]rune(suffix)}, 0
	}

	lcp := c.findLongestCommonPrefix(matchesStr)
	if len(lcp) > len(param) {
		suffix := lcp[len(param):]

		return [][]rune{[]rune(suffix)}, 0
	}

	c.tabPressCount += 1

	if c.tabPressCount == 1 {
		c.terminal.Bell()
		return nil, 0
	}

	fmt.Println()
	sort.Strings(matchesStr)

	for _, m := range matchesStr {
		if matchMapping[m].IsDir() {
			fmt.Printf("%s/  ", m)
		} else {
			fmt.Printf("%s  ", m)
		}
	}

	c.tabPressCount = 0
	fmt.Printf("\n$ %s", input)

	return nil, 0
}

func (c *CustomAutoCompleter) findLongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	prefix := strs[0]

	for _, str := range strs[1:] {
		for !strings.HasPrefix(str, prefix) {
			prefix = prefix[:len(prefix)-1]

			if prefix == "" {
				return ""
			}
		}
	}

	return prefix
}
