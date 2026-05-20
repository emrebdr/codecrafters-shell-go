package cmd

type JobsCmd struct{}

func NewJobsCmd() *JobsCmd {
	return &JobsCmd{}
}

func (j *JobsCmd) RunBackground(params ...string) (string, error) {
	return j.Run(params...)
}

func (j *JobsCmd) Run(params ...string) (string, error) {
	return "", nil
}
