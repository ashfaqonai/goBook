package concurrency

import "context"

// Job is work submitted to the worker pool.
type Job struct {
	ID      int
	Payload string
}

// Result is output produced by a worker.
type Result struct {
	JobID  int
	Output string
}

func process(job Job) Result {
	return Result{
		JobID:  job.ID,
		Output: "done:" + job.Payload,
	}
}

func worker(ctx context.Context, jobs <-chan Job, results chan<- Result) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			res := process(job)
			results <- res
		}
	}
}

// RunWorkerPool runs a fixed-size worker pool over allJobs.
func RunWorkerPool(ctx context.Context, workerCount int, allJobs []Job) []Result {
	jobs := make(chan Job)
	results := make(chan Result)

	for i := 0; i < workerCount; i++ {
		go worker(ctx, jobs, results)
	}

	// submit jobs
	go func() {
		for _, job := range allJobs {
			jobs <- job
		}
		close(jobs)
	}()

	// collect results
	out := make([]Result, 0, len(allJobs))
	for i := 0; i < len(allJobs); i++ {
		out = append(out, <-results)
	}
	return out
}
