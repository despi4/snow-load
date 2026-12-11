package service

import (
	"context"
	"sync"

	"github.com/despi4/snow-load/internal/domain"
	"github.com/despi4/snow-load/internal/repository"
)

// fan out

func SpawnWorkers(ctx context.Context, jobs <-chan domain.Task, droneRepo *repository.DroneRepository, simulation Simulation) chan domain.Result {
	results := make(chan domain.Result)

	var wg sync.WaitGroup

	drones := droneRepo.Snapshot()

	for _, drone := range drones {
		wg.Add(1)
		go Worker(ctx, drone, jobs, results, droneRepo, simulation, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
