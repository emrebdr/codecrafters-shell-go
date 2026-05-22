package cmd

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/completer"
	"github.com/codecrafters-io/shell-starter-go/app/libs"
	"github.com/google/shlex"
)

type Cmd interface {
	Run(params ...string) (string, error)
	RunBackground(params ...string) (string, error)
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
)

func (c CmdEnum) IsValid() bool {
	switch c {
	case CmdExit, CmdEcho, CmdType, CmdPwd, CmdCd, CmdComplete, CmdJobs:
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
}

type JobStatus string

const (
	JobRunning JobStatus = "Running"
	JobDone    JobStatus = "Done"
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
		},
		availableIndexes: libs.NewSortedList(),
		jobs:             make(map[int]*job),
	}

	arr := []int{}
	for i := range 100 {
		arr = append(arr, i+1)
	}
	manager.availableIndexes.Add(arr...)

	completeCmd := NewCompleteCmd()
	manager.completions = completeCmd.GetCompletions()

	manager.cmdMapping = map[CmdEnum]Cmd{
		CmdExit:     NewExitCmd(),
		CmdEcho:     NewEchoCmd(),
		CmdType:     NewTypeCmd(manager.cmdList),
		CmdPwd:      NewPwdCmd(),
		CmdCd:       NewCdCmd(),
		CmdComplete: completeCmd,
		CmdJobs:     NewJobsCmd(manager.jobs),
	}

	return manager
}

func (c *CmdManager) RunCommand(cmd string, output *os.File, errorPath *os.File, isBackgroundProcess bool, params []string) error {
	cmdEnum := CmdEnum(cmd)

	if cmdEnum.IsValid() {
		if isBackgroundProcess {
			c.cmdMapping[cmdEnum].RunBackground(params...)

			return nil
		} else {
			res, err := c.cmdMapping[cmdEnum].Run(params...)

			return c.write(res, err, output, errorPath)
		}
	} else {
		err := c.runExternalCommandIfExists(cmd, output, errorPath, isBackgroundProcess, params)
		if err != nil {
			return c.writeError(err, errorPath)
		}

		return nil
	}
}

func (c *CmdManager) ParseCommandString(cmdString string) (string, []string, *os.File, *os.File, bool, error) {
	if len(cmdString) == 0 {
		return "", nil, nil, nil, false, fmt.Errorf("invalid command string")
	}

	cmdParts, err := shlex.Split(cmdString)
	if err != nil {
		return "", nil, nil, nil, false, fmt.Errorf("invalid command string with err: %w", err)
	}

	output, outputIndex := c.determineOutputPath(cmdParts)
	errorPath, errorPathIndex := c.determineErrorPath(cmdParts)
	isBackgroundProcess := false

	if outputIndex != -1 && errorPathIndex != -1 {
		index := int(math.Min(float64(outputIndex), float64(errorPathIndex)))
		cmdParts = cmdParts[:index]
	} else if outputIndex != -1 {
		cmdParts = cmdParts[:outputIndex]
	} else if errorPathIndex != -1 {
		cmdParts = cmdParts[:errorPathIndex]
	}

	if cmdParts[len(cmdParts)-1] == "&" {
		isBackgroundProcess = true
		cmdParts = cmdParts[:len(cmdParts)-1]
	}

	return cmdParts[0], cmdParts[1:], output, errorPath, isBackgroundProcess, nil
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

func (c *CmdManager) runExternalCommandIfExists(cmdString string, output *os.File, errorPath *os.File, isBackgroundProces bool, params []string) error {
	cmdPath := libs.SearchInExecutables(cmdString)
	if cmdPath == "" {
		return fmt.Errorf("%s: command not found", cmdString)
	}

	cmd := exec.Command(cmdString, params...)
	cmd.Stdout = output
	cmd.Stderr = errorPath

	if isBackgroundProces {
		_ = cmd.Start()
		res := c.addJob(cmd.Process.Pid, fmt.Sprintf("%s %s", cmdString, strings.Join(params, " ")), cmd)

		return c.write(res, nil, output, errorPath)
	} else {
		_ = cmd.Run()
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

func (c *CmdManager) determineOutputPath(cmdParts []string) (*os.File, int) {
	output, index := c.determineWriteOnlyOutputFile(cmdParts)
	if index == -1 {
		output, index = c.determineAppendOnlyOutputFile(cmdParts)
	}

	return output, index
}

func (c *CmdManager) determineWriteOnlyOutputFile(cmdParts []string) (*os.File, int) {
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

func (c *CmdManager) determineAppendOnlyOutputFile(cmdParts []string) (*os.File, int) {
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

func (c *CmdManager) determineErrorPath(cmdParts []string) (*os.File, int) {
	errorFile, index := c.determineWriteOnlyErrorFile(cmdParts)
	if index == -1 {
		errorFile, index = c.determineAppendOnlyErrorFile(cmdParts)
	}

	return errorFile, index
}

func (c *CmdManager) determineWriteOnlyErrorFile(cmdParts []string) (*os.File, int) {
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

func (c *CmdManager) determineAppendOnlyErrorFile(cmdParts []string) (*os.File, int) {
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

func (c *CmdManager) write(res string, cmdErr error, output *os.File, errorPath *os.File) error {
	if cmdErr != nil {
		return c.writeError(cmdErr, errorPath)
	}

	return c.writeOutput(res, output)
}

func (c *CmdManager) writeOutput(res string, output *os.File) error {
	if res != "" {
		if _, err := output.WriteString(res + "\n"); err != nil {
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

func (c *CmdManager) writeError(cmdErr error, errorPath *os.File) error {
	output := fmt.Sprintf("%s\n", cmdErr.Error())
	_, err := errorPath.WriteString(output)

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
