package cmd

type JobsCmd struct{}

func NewJobsCmd() *JobsCmd {
	return &JobsCmd{}
}

func (j *JobsCmd) Run(params ...string) (string, error) {
	return "", nil
}
