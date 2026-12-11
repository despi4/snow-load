package service

import (
	"context"
	"fmt"
	"time"

	"sync"

	"github.com/despi4/snow-load/internal/domain"
)

func Worker(ctx context.Context, drone domain.Drone, jobs <-chan domain.Task, results chan<- domain.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			start := time.Now()
			drone.Assign(job)
			fmt.Printf("DRONE[%d]: Take mission [%d-%d], load is %s\n", drone.ID, drone.TaskID, job.ID, job.LoadType)

			// Здесь имитация выполнения или проверка дедлайна / ctx
			select {
			case <-ctx.Done():
				return
			case <-time.After(100 * time.Millisecond):
			}

			fmt.Printf("DRONE[%d]: Mission Accomplish[%d]\n", drone.ID, job.ID)
			job.Status = domain.COMPLETED

			result := domain.Result{
				TaskID:   job.ID,
				DroneID:  drone.ID,
				Duration: time.Since(start),
				Status:   domain.COMPLETED,
				Error:    "",
			}

			select {
			case results <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}
