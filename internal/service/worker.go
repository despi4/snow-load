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
		if ctx.Err() != nil {
			return
		}

		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			result := execute(ctx, drone, job)

			select {
			case <-ctx.Done():
				return
			case <-time.After(100 * time.Millisecond):
			}

			select {
			case results <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}

func execute(ctx context.Context, d domain.Drone, task domain.Task) domain.Result {
	var res domain.Result
	start := time.Now()

	// task assigning
	d.TaskID = task.ID
	d.District = task.District
	d.ToAddress = task.ToAddress
	d.LoadType = task.LoadType
	d.Status = domain.LOADING
	d.Error = ""

	task.Status = domain.ACCEPTED
	fmt.Printf("DRONE[%d]: take mission %d\n", d.ID, d.TaskID)
	time.Sleep(time.Millisecond * 100)

	// load delivering
	d.Status = domain.INTRANSIT
	fmt.Printf("DRONE[%d]: Load onboard. En route to %s\n", d.ID, d.ToAddress)
	time.Sleep(time.Millisecond * 100)

	// drone near with adress
	d.Status = domain.DELIVERING
	fmt.Printf("DRONE[%d]: Load near with adress %s\n", d.ID, d.ToAddress)
	time.Sleep(time.Millisecond * 50)

	// load is delivered
	task.Status = domain.COMPLETED
	d.Status = domain.DELIVERED
	fmt.Printf("DRONE[%d]: Mission acomplish, %s delivered\n", d.ID, d.LoadType)

	res = domain.Result{
		TaskID:   task.ID,
		DroneID:  d.ID,
		Duration: time.Since(start),
		Status:   domain.COMPLETED,
		Error:    "",
	}

	return res
}
