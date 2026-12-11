package service

import (
	"context"
	"sync"

	"github.com/despi4/snow-load/internal/domain"
)

// fan out

func SpawnWorkers(ctx context.Context, jobs <-chan domain.Task, drones []domain.Drone) chan domain.Result {
	results := make(chan domain.Result)

	var wg sync.WaitGroup

	for _, drone := range drones {
		wg.Add(1)
		go Worker(ctx, drone, jobs, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
