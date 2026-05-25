package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/completer"
	"github.com/codecrafters-io/shell-starter-go/app/libs"
	"github.com/google/shlex"
)

type Cmd interface {
	Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error
}

type CmdEnum string

const (
	CmdExit     CmdEnum = "exit"
	CmdEcho     CmdEnum = "echo"
	CmdType     CmdEnum = "type"
	CmdPwd      CmdEnum = "pwd"
	CmdCd       CmdEnum = "cd"
	CmdComplete CmdEnum = "complete"
	CmdJobs     CmdEnum = "jobs"
	CmdHistory  CmdEnum = "history"
	CmdDeclare  CmdEnum = "declare"
)

func (c CmdEnum) IsValid() bool {
	switch c {
	case CmdExit, CmdEcho, CmdType, CmdPwd, CmdCd, CmdComplete, CmdJobs, CmdHistory, CmdDeclare:
		return true
	default:
		return false
	}
}

type CmdManager struct {
	cmdMapping  map[CmdEnum]Cmd
	cmdList     map[string]bool
	completions map[string]string

	availableIndexes *libs.SortedList
	jobs             map[int]*job
	commandHistory   *[]*Command
	lastAppend       int
	variables        map[string]string
}

type JobStatus string

const (
	JobRunning JobStatus = "Running"
	JobDone    JobStatus = "Done"
)

var (
	VariableRegex = regexp.MustCompile(`\$\{([a-zA-Z_][a-zA-Z0-9_]*)\}|\$([a-zA-Z_][a-zA-Z0-9_]*)`)
)

type job struct {
	input   string
	pid     int
	status  JobStatus
	counter int
	done    chan error
}

func NewCmdManager() *CmdManager {
	manager := &CmdManager{
		cmdList: map[string]bool{
			string(CmdExit):     true,
			string(CmdEcho):     true,
			string(CmdType):     true,
			string(CmdPwd):      true,
			string(CmdCd):       true,
			string(CmdComplete): true,
			string(CmdJobs):     true,
			string(CmdHistory):  true,
			string(CmdDeclare):  true,
		},
		availableIndexes: libs.NewSortedList(),
		commandHistory:   &[]*Command{},
		jobs:             make(map[int]*job),
		lastAppend:       0,
		variables:        make(map[string]string),
	}

	arr := []int{}
	for i := range 100 {
		arr = append(arr, i+1)
	}
	manager.availableIndexes.Add(arr...)

	completeCmd := NewCompleteCmd()
	manager.completions = completeCmd.GetCompletions()
	manager.loadHistoryFileFromEnv()

	manager.cmdMapping = map[CmdEnum]Cmd{
		CmdExit:     NewExitCmd(),
		CmdEcho:     NewEchoCmd(),
		CmdType:     NewTypeCmd(manager.cmdList),
		CmdPwd:      NewPwdCmd(),
		CmdCd:       NewCdCmd(),
		CmdComplete: completeCmd,
		CmdJobs:     NewJobsCmd(manager.jobs),
		CmdHistory:  NewHistoryCmd(manager.commandHistory),
		CmdDeclare:  NewDeclareCmd(manager.variables),
	}

	return manager
}

func (c *CmdManager) Run(allCmd []*Command) error {
	if len(allCmd) == 0 {
		return nil
	}

	*c.commandHistory = append(*c.commandHistory, allCmd...)

	for _, cmd := range allCmd {
		if cmd.Cmd == string(CmdExit) {
			c.appendHistoryToFileOnExit()
		}
	}

	var wg sync.WaitGroup

	for i := 0; i < len(allCmd)-1; i++ {
		reader, writer, err := os.Pipe()
		if err != nil {
			return err
		}

		allCmd[i].Output = writer
		allCmd[i+1].Input = reader
	}

	for _, command := range allCmd {
		wg.Add(1)

		go func(cmd *Command) {
			defer wg.Done()

			if file, ok := cmd.Output.(*os.File); ok {
				if file != os.Stdout && file != os.Stderr {
					defer file.Close()
				}
			}

			_ = c.runSingle(cmd)
		}(command)
	}

	wg.Wait()

	completedJobsResult := c.printCompletedJobs()

	if completedJobsResult != "" {
		fmt.Fprintln(os.Stdout, completedJobsResult)
	}

	return nil
}

func (c *CmdManager) runSingle(cmd *Command) error {
	cmdEnum := CmdEnum(cmd.Cmd)

	if cmdEnum.IsValid() {
		return c.runBuiltin(cmdEnum, cmd)
	}

	return c.runExternal(cmd)
}

func (c *CmdManager) runBuiltin(cmdEnum CmdEnum, cmd *Command) error {
	return c.cmdMapping[cmdEnum].Run(
		cmd.Input,
		cmd.Output,
		cmd.ErrorPath,
		cmd.Params...,
	)
}

type Command struct {
	Cmd    string
	Params []string

	Input     io.Reader
	Output    io.Writer
	ErrorPath io.Writer

	IsBackgroundProcess bool
}

func (c *CmdManager) Parse(cmdString string) ([]*Command, error) {
	commandList, err := Parse(cmdString)
	if err != nil {
		return nil, err
	}

	for _, cmd := range commandList {
		newParams := []string{}
		for _, param := range cmd.Params {
			result := VariableRegex.ReplaceAllStringFunc(param, func(match string) string {
				sub := VariableRegex.FindStringSubmatch(match)

				key := sub[1]
				if key == "" {
					key = sub[2]
				}

				if val, ok := c.variables[key]; ok {
					return val
				}

				return ""
			})

			if result != "" {
				newParams = append(newParams, result)
			}
		}

		cmd.Params = newParams
	}

	return commandList, err
}

func Parse(cmdString string) ([]*Command, error) {
	if cmdString == "" {
		return nil, fmt.Errorf("invalid command string")
	}

	parts := strings.Split(cmdString, "|")

	commands := make([]*Command, 0, len(parts))

	for _, part := range parts {
		cmdParts, err := shlex.Split(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}

		if len(cmdParts) == 0 {
			return nil, fmt.Errorf("empty command")
		}

		outputPath := determineOutputPath(cmdParts)
		errorPath := determineErrorPath(cmdParts)
		cmdParts = removeRedirectParts(cmdParts)

		cmd := &Command{
			Cmd:       cmdParts[0],
			Params:    cmdParts[1:],
			Input:     os.Stdin,
			Output:    outputPath,
			ErrorPath: errorPath,
		}

		if len(cmd.Params) > 0 {
			last := cmd.Params[len(cmd.Params)-1]

			if last == "&" {
				cmd.IsBackgroundProcess = true
				cmd.Params = cmd.Params[:len(cmd.Params)-1]
			}
		}

		commands = append(commands, cmd)
	}

	return commands, nil
}

func (c *CmdManager) PrepareAutoCompleter() *completer.CustomAutoCompleter {
	commandList := slices.Concat(
		c.bindBuiltInCommandsForAutoCompleter(),
		c.bindExternalCommandsForAutoCompleter(),
	)
	sort.Strings(commandList)

	commands := []readline.PrefixCompleterInterface{}

	for _, cmd := range commandList {
		commands = append(commands, readline.PcItem(cmd))
	}

	autoCompleter := readline.NewPrefixCompleter(commands...)
	customAutoCompleter := completer.NewCustomAutoCompleter(autoCompleter, c.completions)

	return customAutoCompleter
}

func (c *CmdManager) bindBuiltInCommandsForAutoCompleter() []string {
	commandList := []string{}

	for command := range c.cmdList {
		commandList = append(commandList, command)
	}

	return commandList
}

func (c *CmdManager) bindExternalCommandsForAutoCompleter() []string {
	commandList := []string{}

	for path := range strings.SplitSeq(os.Getenv("PATH"), ":") {
		entries, err := os.ReadDir(path)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if _, ok := c.cmdList[entry.Name()]; ok {
				continue
			}

			binPath := filepath.Join(path, entry.Name())
			if libs.HasCmdExecutePermission(binPath) {
				commandList = append(commandList, entry.Name())
			}
		}
	}

	return commandList
}

func (c *CmdManager) runExternal(cmd *Command) error {
	cmdPath := libs.SearchInExecutables(cmd.Cmd)
	if cmdPath == "" {
		_, err := fmt.Fprintln(cmd.ErrorPath, fmt.Errorf("%s: command not found", cmd.Cmd))
		return err
	}

	execCmd := exec.Command(cmd.Cmd, cmd.Params...)
	execCmd.Stdin = cmd.Input
	execCmd.Stdout = cmd.Output
	execCmd.Stderr = cmd.ErrorPath

	if cmd.IsBackgroundProcess {
		_ = execCmd.Start()
		res := c.addJob(execCmd.Process.Pid, fmt.Sprintf("%s %s", cmd.Cmd, strings.Join(cmd.Params, " ")), execCmd)

		return c.write(res, nil, cmd.Output, cmd.ErrorPath)
	} else {
		_ = execCmd.Run()
	}

	return nil
}

func (c *CmdManager) addJob(pid int, input string, cmd *exec.Cmd) string {
	counter := c.availableIndexes.PopItem()
	j := &job{
		pid:     pid,
		input:   input,
		status:  JobRunning,
		counter: counter,
		done:    make(chan error, 1),
	}

	go func(j *job, cmd *exec.Cmd) {
		err := cmd.Wait()

		j.status = JobDone
		j.done <- err
	}(j, cmd)

	c.jobs[counter] = j

	return c.printBackgroundProcess(pid, counter)
}

func (c *CmdManager) printBackgroundProcess(pid int, counter int) string {
	res := fmt.Sprintf("[%d] %d", counter, pid)

	return res
}

func removeRedirectParts(cmdParts []string) []string {
	result := []string{}

	for i := 0; i < len(cmdParts); i++ {
		switch cmdParts[i] {
		case ">", "1>", ">>", "1>>", "2>", "2>>":
			i++
		default:
			result = append(result, cmdParts[i])
		}
	}

	return result
}

func determineOutputPath(cmdParts []string) *os.File {
	output, index := determineWriteOnlyOutputFile(cmdParts)
	if index == -1 {
		output, index = determineAppendOnlyOutputFile(cmdParts)
	}

	return output
}

func determineWriteOnlyOutputFile(cmdParts []string) (*os.File, int) {
	outputFile := os.Stdout

	index := slices.Index(cmdParts, ">")
	if index == -1 {
		index = slices.Index(cmdParts, "1>")
	}

	if index != -1 {
		path := cmdParts[index+1]

		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
		if err != nil {
			return outputFile, index
		}

		outputFile = file
	}

	return outputFile, index
}

func determineAppendOnlyOutputFile(cmdParts []string) (*os.File, int) {
	outputFile := os.Stdout

	index := slices.Index(cmdParts, ">>")
	if index == -1 {
		index = slices.Index(cmdParts, "1>>")
	}

	if index != -1 {
		path := cmdParts[index+1]

		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return outputFile, index
		}

		outputFile = file
	}

	return outputFile, index
}

func determineErrorPath(cmdParts []string) *os.File {
	errorFile, index := determineWriteOnlyErrorFile(cmdParts)
	if index == -1 {
		errorFile, index = determineAppendOnlyErrorFile(cmdParts)
	}

	return errorFile
}

func determineWriteOnlyErrorFile(cmdParts []string) (*os.File, int) {
	errorFile := os.Stderr

	index := slices.Index(cmdParts, "2>")
	if index != -1 {
		path := cmdParts[index+1]

		file, err := os.OpenFile(path, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
		if err != nil {
			return errorFile, index
		}

		errorFile = file
	}

	return errorFile, index
}

func determineAppendOnlyErrorFile(cmdParts []string) (*os.File, int) {
	errorFile := os.Stderr

	index := slices.Index(cmdParts, "2>>")
	if index != -1 {
		path := cmdParts[index+1]

		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return errorFile, index
		}

		errorFile = file
	}

	return errorFile, index
}

func (c *CmdManager) write(res string, cmdErr error, output io.Writer, errorPath io.Writer) error {
	if cmdErr != nil {
		return c.writeError(cmdErr, errorPath)
	}

	return c.writeOutput(res, output)
}

func (c *CmdManager) writeOutput(res string, output io.Writer) error {
	if res != "" {
		if _, err := output.Write([]byte(res + "\n")); err != nil {
			return err
		}
	}

	jobsRes := c.printCompletedJobs()

	if jobsRes != "" {
		if _, err := os.Stdout.WriteString(jobsRes + "\n"); err != nil {
			return err
		}
	}

	return nil
}

func (c *CmdManager) writeError(cmdErr error, errorPath io.Writer) error {
	output := fmt.Sprintf("%s\n", cmdErr.Error())
	_, err := errorPath.Write([]byte(output))

	return err
}

func (c *CmdManager) printCompletedJobs() string {
	jobs := c.getCompletedJobs()
	keys := make([]int, 0, len(jobs))
	for k := range jobs {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	if len(keys) == 0 {
		return ""
	}

	var output strings.Builder

	for i, k := range keys {
		job := jobs[k]

		marker := " "

		if i == len(keys)-1 {
			marker = "+"
		} else if i == len(keys)-2 {
			marker = "-"
		}

		output.WriteString(
			fmt.Sprintf("[%d]%s %2s %24s", k, marker, job.status, job.input),
		)

		if i != len(keys)-1 {
			output.WriteString("\n")
		}
	}

	c.removeCompletedJobs()

	return output.String()
}

func (c *CmdManager) getCompletedJobs() map[int]job {
	jobs := map[int]job{}

	for _, j := range c.jobs {
		if j.status == JobDone {
			jobs[j.counter] = *j
		}
	}

	return jobs
}

func (c *CmdManager) removeCompletedJobs() {
	freeIndexes := []int{}
	for index, j := range c.jobs {
		if j.status == JobDone {
			delete(c.jobs, index)
			freeIndexes = append(freeIndexes, index)
		}
	}

	c.availableIndexes.Add(freeIndexes...)
}

func (c *CmdManager) loadHistoryFileFromEnv() {
	path := os.Getenv("HISTFILE")
	if path != "" {
		loadHistoryFile(path, c.commandHistory)
		c.lastAppend = len(*c.commandHistory)
	}
}

func (c *CmdManager) appendHistoryToFileOnExit() {
	path := os.Getenv("HISTFILE")
	if path != "" {
		appendHistoryToFile(path, c.commandHistory, &c.lastAppend)
	}
}
