package builtin

import (
	"cmp"
	"container/heap"
	"fmt"
	"io"
	"slices"

	"codeberg.org/raphaeltannous/goSH/internal/datastructures"
)

type BackgroundJobs struct {
	jobs map[int]*Command

	availableIds *datastructures.MinHeap
	count        int
}

func NewBackgroundJobs() *BackgroundJobs {
	return &BackgroundJobs{
		jobs: make(map[int]*Command),

		availableIds: &datastructures.MinHeap{},
		count:        1,
	}
}

func (bgJobs *BackgroundJobs) listJobs() [][]any {
	result := make([][]any, 0)

	for i, job := range bgJobs.jobs {
		status := ""
		if job.Execution.ProcessState != nil { // Done
			status = "Done"
			job.Cmd = job.Cmd[:len(job.Cmd)-1]
			defer func() {
				heap.Push(bgJobs.availableIds, i)
				delete(bgJobs.jobs, i)
			}()
		} else { // Running
			status = "Running"
		}

		result = append(result, []any{i, fmt.Sprintf("[%d]%%s  %-24s%s\n", i, status, string(job.Cmd)), status})
	}

	slices.SortFunc(result, func(a, b []any) int {
		return cmp.Compare(a[0].(int), b[0].(int))
	})

	for i, job := range result {
		mark := " "
		switch i {
		case len(result) - 2:
			mark = "-"
		case len(result) - 1:
			mark = "+"
		}

		job[1] = fmt.Sprintf(job[1].(string), mark)
	}

	return result
}

func (bgJobs *BackgroundJobs) ListFinishedJobs(stdout io.Writer) {
	result := bgJobs.listJobs()

	for _, job := range result {
		if job[2].(string) == "Done" {
			fmt.Fprint(stdout, job[1].(string))
		}
	}
}

func (bgJobs *BackgroundJobs) ListJobs(stdout io.Writer) {
	result := bgJobs.listJobs()

	for _, job := range result {
		fmt.Fprint(stdout, job[1].(string))
	}
}

func (bgJobs *BackgroundJobs) Len() int {
	return len(bgJobs.jobs)
}

func (bgJobs *BackgroundJobs) Add(command *Command) {
	bid := bgJobs.count
	if bgJobs.availableIds.Len() > 0 {
		bid = heap.Pop(bgJobs.availableIds).(int)
	} else {
		bgJobs.count++
	}

	bgJobs.jobs[bid] = command
}

func (bgJobs *BackgroundJobs) Execute(
	command *Command,
	processId chan<- int,
	backgroundId chan<- int,
) {
	cmd := command.Execution

	cmd.Start()
	defer cmd.Wait()

	processId <- cmd.Process.Pid

	bgJobs.Add(command)
	backgroundId <- bgJobs.Len()
}
