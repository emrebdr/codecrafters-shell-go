package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type JobsCmd struct {
	jobs map[int]*job
}

func NewJobsCmd(jobs map[int]*job) *JobsCmd {
	return &JobsCmd{
		jobs: jobs,
	}
}

func (j *JobsCmd) Run(stdin io.Reader, stdout io.Writer, stderr io.Writer, params ...string) error {
	keys := make([]int, 0, len(j.jobs))
	for k := range j.jobs {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	if len(keys) == 0 {
		return nil
	}

	var output strings.Builder

	for i, k := range keys {
		job := j.jobs[k]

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

	j.removeCompletedJobs()

	_, err := fmt.Fprintln(stdout, output.String())
	return err
}

func (j *JobsCmd) removeCompletedJobs() {
	for index, job := range j.jobs {
		if job.status == JobDone {
			delete(j.jobs, index)
		}
	}
}
