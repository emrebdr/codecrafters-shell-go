package completer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/chzyer/readline"
)

type CustomAutoCompleter struct {
	autoCompleter readline.AutoCompleter
	terminal      *readline.Terminal
	completions   map[string]string

	lastInput     string
	tabPressCount int
}

func NewCustomAutoCompleter(autoCompleter readline.AutoCompleter, completions map[string]string) *CustomAutoCompleter {
	return &CustomAutoCompleter{
		autoCompleter: autoCompleter,
		completions:   completions,
	}
}

func (c *CustomAutoCompleter) Do(line []rune, pos int) ([][]rune, int) {
	input := string(line[:pos])

	if input != c.lastInput {
		c.tabPressCount = 0
		c.lastInput = input
	}

	parts := strings.Split(input, " ")
	if _, ok := c.completions[parts[0]]; ok {
		return c.completeCompletion(input)
	}

	if len(parts) > 1 {
		lastParam := parts[len(parts)-1]

		return c.parameterCompletion(input, lastParam)
	}

	return c.commandCompletion(line, pos)
}

func (c *CustomAutoCompleter) SetTerminal(terminal *readline.Terminal) {
	c.terminal = terminal
}

func (c *CustomAutoCompleter) completeCompletion(input string) ([][]rune, int) {
	parts := strings.Fields(input)

	if len(parts) == 0 {
		c.tabPressCount = 0
		return nil, 0
	}

	os.Setenv("COMP_LINE", input)
	os.Setenv("COMP_POINT", strconv.Itoa(len(input)))

	cmdName := parts[0]

	var currentWord string
	var prevWord string

	if strings.HasSuffix(input, " ") {
		currentWord = ""

		if len(parts) >= 1 {
			prevWord = parts[len(parts)-1]
		}
	} else {
		currentWord = parts[len(parts)-1]

		if len(parts) >= 2 {
			prevWord = parts[len(parts)-2]
		}
	}

	path := c.completions[cmdName]

	out, err := exec.Command(path, cmdName, currentWord, prevWord).Output()
	if err != nil {
		c.tabPressCount = 0
		c.terminal.Bell()
		return nil, 0
	}

	completion := strings.TrimSpace(string(out))

	if completion == "" {
		c.terminal.Bell()
		return nil, 0
	}

	matches := strings.Fields(completion)

	if len(matches) == 1 {
		c.tabPressCount = 0
		suffix := completion[len(currentWord):] + " "

		return [][]rune{[]rune(suffix)}, 0
	}

	lcp := c.findLongestCommonPrefix(matches)
	if len(lcp) > len(currentWord) {
		suffix := lcp[len(currentWord):]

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
