package service

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/despi4/snow-load/internal/domain"
	"github.com/despi4/snow-load/internal/repository"
)

// Simulation задаёт длительности этапов и возможную ошибку доставки.
// StageError вызывается разными workers, поэтому функция должна быть безопасна
// для одновременных вызовов. nil означает отсутствие ошибок доставки.
type Simulation struct {
	LoadingDelay  time.Duration
	FlightDelay   time.Duration
	DeliveryDelay time.Duration
	StageError    func(status string) string
}

func DefaultSimulation() Simulation {
	return Simulation{
		LoadingDelay:  100 * time.Millisecond,
		FlightDelay:   100 * time.Millisecond,
		DeliveryDelay: 50 * time.Millisecond,
		StageError:    droneState,
	}
}

func Worker(ctx context.Context, drone domain.Drone, jobs <-chan domain.Task, results chan<- domain.Result, droneRepo *repository.DroneRepository, simulation Simulation, wg *sync.WaitGroup) {
	defer wg.Done()

	// При отмене продолжаем читать принятую очередь до её закрытия.
	// execute вернёт canceled без выполнения доставки.
	for job := range jobs {
		result := execute(ctx, drone, job, droneRepo, simulation)

		// Сборщик должен читать results до закрытия, даже после отмены ctx.
		results <- result
	}
}

func execute(parent context.Context, d domain.Drone, task domain.Task, droneRepo *repository.DroneRepository, simulation Simulation) (res domain.Result) {
	start := time.Now()
	res = domain.Result{
		TaskID:  task.ID,
		DroneID: d.ID,
		Status:  domain.COMPLETED,
	}
	defer func() {
		// Текущего задания больше нет. Причину последнего исхода сохраняем
		// до начала следующей доставки, которая очистит Error.
		idle := domain.Drone{ID: d.ID, Status: domain.IDLE, Error: res.Error}
		if err := droneRepo.ChangeInfo(idle); err != nil {
			setRepositoryError(&res, err)
		}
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
		{domain.LOADING, simulation.LoadingDelay},
		{domain.INTRANSIT, simulation.FlightDelay},
		{domain.DELIVERING, simulation.DeliveryDelay},
	}

	for _, stage := range stages {
		d.Status = stage.status
		if err := droneRepo.ChangeInfo(d); err != nil {
			setRepositoryError(&res, err)
			return res
		}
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

		if simulation.StageError == nil {
			continue
		}
		if msg := simulation.StageError(stage.status); msg != "" {
			res.Status = domain.FAILED
			res.Error = msg

			if parent.Err() != nil {
				res.Status = domain.CANCELED
				res.Error = parent.Err().Error()
			}
			return res
		}
	}

	d.Status = domain.DELIVERED
	if err := droneRepo.ChangeInfo(d); err != nil {
		setRepositoryError(&res, err)
		return res
	}
	fmt.Printf("DRONE[%d]: mission %d accomplished, %s delivered\n", d.ID, d.TaskID, d.LoadType)

	return res
}

func setRepositoryError(res *domain.Result, err error) {
	if res.Status != domain.CANCELED {
		res.Status = domain.FAILED
	}
	message := fmt.Sprintf("update drone state: %v", err)
	if res.Error == "" {
		res.Error = message
	} else if res.Error != message {
		res.Error += "; " + message
	}
}

func droneState(status string) string {
	n := rand.Int()

	switch status {
	case domain.INTRANSIT:
		if n%13 == 0 {
			return domain.STRONGWIND
		}
		if n%17 == 0 {
			return domain.BLIZZARD
		}
		if n%23 == 0 {
			return domain.DRONE_MALFUNCTION
		}
		if n%31 == 0 {
			return domain.LOW_BATTERY
		}
	case domain.DELIVERING:
		if n%23 == 0 {
			return domain.CUSTOMER_UNAVAILABLE
		}
	}

	return ""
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
