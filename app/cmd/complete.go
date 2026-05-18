package cmd

type CompleteCmd struct{}

func NewCompleteCmd() *CompleteCmd {
	return &CompleteCmd{}
}

func (e *CompleteCmd) Run(params ...string) (string, error) {
	return "", nil
}
