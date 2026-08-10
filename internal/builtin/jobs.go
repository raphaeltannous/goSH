package builtin

import "io"

type Jobs struct {
	BuiltinCommand

	bgJobs *BackgroundJobs
}

func (j *Jobs) Run() error {
	defer func() {
		if j.IsPiped {
			io.Copy(io.Discard, j.Stdin)
		}
	}()

	j.bgJobs.ListJobs(j.Stdout)

	return nil
}
