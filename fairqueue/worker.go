package main

import (
	"context"
	"log"
	"time"
)

type Queue interface {
	Pop(ctx context.Context) (jobID int64, ok bool, err error)
	Complete(ctx context.Context, jobID int64) error
}

func worker(ctx context.Context, q Queue, taskDelay, pollInterval time.Duration) {
	for ctx.Err() == nil {
		jobID, ok, err := q.Pop(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("pop: %v", err)
				time.Sleep(pollInterval)
			}
			continue
		}
		if !ok {
			time.Sleep(pollInterval)
			continue
		}

		time.Sleep(taskDelay) 

		if err := q.Complete(context.Background(), jobID); err != nil {
			log.Printf("complete job %d: %v", jobID, err)
		}
	}
}