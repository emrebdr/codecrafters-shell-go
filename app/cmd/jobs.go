package cmd

import (
	"fmt"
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

func (j *JobsCmd) RunBackground(params ...string) (string, error) {
	return j.Run(params...)
}

func (j *JobsCmd) Run(params ...string) (string, error) {
	keys := make([]int, 0, len(j.jobs))
	for k := range j.jobs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i] > keys[j]
	})

	if len(keys) == 0 {
		return "", nil
	}

	var output strings.Builder
	latestJob := j.jobs[keys[0]]
	output.WriteString(fmt.Sprintf("[%d]+ %2s %24s", keys[0], latestJob.status, latestJob.input))

	for _, k := range keys[1:] {
		job := j.jobs[k]
		output.WriteString(fmt.Sprintf("\n[%d] %2s %24s", k, job.status, job.input))
	}

	return output.String(), nil
}
