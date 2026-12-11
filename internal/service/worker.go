package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/despi4/snow-load/internal/domain"
)

func Worker(ctx context.Context, drone domain.Drone, jobs <-chan domain.Task, results chan<- domain.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	// При отмене продолжаем читать принятую очередь до её закрытия.
	// execute вернёт canceled без выполнения доставки.
	for job := range jobs {
		result := execute(ctx, &drone, job)

		// Сборщик должен читать results до закрытия, даже после отмены ctx.
		results <- result
	}
}

func execute(parent context.Context, d *domain.Drone, task domain.Task) (res domain.Result) {
	start := time.Now()
	res = domain.Result{
		TaskID:  task.ID,
		DroneID: d.ID,
		Status:  domain.COMPLETED,
	}
	defer func() {
		res.Duration = time.Since(start)
	}()

	if err := parent.Err(); err != nil {
		res.Status = domain.CANCELED
		res.Error = err.Error()
		return res
	}

	taskCtx, cancel := context.WithTimeout(parent, task.Timeout)
	defer cancel()

	d.TaskID = task.ID
	d.District = task.District
	d.ToAddress = task.ToAddress
	d.LoadType = task.LoadType
	d.Error = ""

	fmt.Printf("DRONE[%d]: take mission %d\n", d.ID, d.TaskID)

	stages := []struct {
		status string
		delay  time.Duration
	}{
		{domain.LOADING, 100 * time.Millisecond},
		{domain.INTRANSIT, 100 * time.Millisecond},
		{domain.DELIVERING, 50 * time.Millisecond},
	}

	for _, stage := range stages {
		d.Status = stage.status
		fmt.Printf("DRONE[%d]: mission %d, stage %s\n", d.ID, d.TaskID, d.Status)

		if err := wait(taskCtx, stage.delay); err != nil {
			res.Status = domain.FAILED
			res.Error = err.Error()

			// Timeout центра — отмена, timeout самого задания — ошибка.
			if parent.Err() != nil {
				res.Status = domain.CANCELED
				res.Error = parent.Err().Error()
			}
			return res
		}
	}

	d.Status = domain.DELIVERED
	fmt.Printf("DRONE[%d]: mission %d accomplished, %s delivered\n", d.ID, d.TaskID, d.LoadType)

	return res
}

func wait(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}
