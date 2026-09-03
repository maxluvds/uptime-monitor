package dispatcher

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type Worker struct {
	ID        int
	JobChan   <-chan Job
	CheckFunc func(ctx context.Context, targetID uuid.UUID, url string) error
	wg        *sync.WaitGroup
	ctx       context.Context
}

func NewWorker(
	id int,
	jobChan <-chan Job,
	checkFunc func(ctx context.Context, targetID uuid.UUID, url string) error,
	wg *sync.WaitGroup,
	ctx context.Context,
) *Worker {
	return &Worker{
		ID:        id,
		JobChan:   jobChan,
		CheckFunc: checkFunc,
		wg:        wg,
		ctx:       ctx,
	}
}

func (w *Worker) Start() {
	defer w.wg.Done()

	fmt.Printf("Worker %d started\n", w.ID)

	for {
		select {
		case job, ok := <-w.JobChan:
			if !ok {
				fmt.Printf("Worker %d: job channel closed\n", w.ID)
				return
			}
			fmt.Printf("Worker %d: checking %s\n", w.ID, job.URL)

			if err := w.CheckFunc(w.ctx, job.TargetID, job.URL); err != nil {
				fmt.Printf("Worker %d: check failed: %v\n", w.ID, err)
			}

		case <-w.ctx.Done():
			fmt.Printf("Worker %d: context cancelled\n", w.ID)
			return
		}
	}
}
