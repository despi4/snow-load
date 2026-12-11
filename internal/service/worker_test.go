package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/despi4/snow-load/internal/domain"
	"github.com/despi4/snow-load/internal/repository"
)

func TestExecutePublishesStagesAndResetsDrone(t *testing.T) {
	r := repository.NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 7, Status: domain.IDLE, Error: "previous error"})
	var stages []string
	simulation := Simulation{StageError: func(status string) string {
		stages = append(stages, status)
		drone := r.Snapshot()[0]
		if drone.Status != status || drone.TaskID != 42 || drone.Error != "" {
			t.Errorf("incorrect live state: %+v", drone)
		}
		if drone.ToAddress != "Достык, 10" || drone.LoadType != domain.MEDICAL_KIT {
			t.Errorf("missing mission details: %+v", drone)
		}
		return ""
	}}
	result := execute(context.Background(), domain.Drone{ID: 7}, domain.Task{
		ID: 42, Timeout: time.Second, ToAddress: "Достык, 10", LoadType: domain.MEDICAL_KIT,
	}, r, simulation)
	if result.Status != domain.COMPLETED || result.Error != "" || result.TaskID != 42 || result.DroneID != 7 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if got := strings.Join(stages, ","); got != "loading,in_transit,delivering" {
		t.Fatalf("incorrect stage order: %s", got)
	}
	if got := r.Snapshot()[0]; got != (domain.Drone{ID: 7, Status: domain.IDLE}) {
		t.Fatalf("drone must be idle without previous mission details: %+v", got)
	}
}

func TestExecuteOutcome(t *testing.T) {
	tests := []struct {
		name          string
		taskTimeout   time.Duration
		parentTimeout time.Duration
		cancelParent  bool
		simulation    Simulation
		wantStatus    string
		wantError     string
	}{
		{name: "completed", taskTimeout: time.Second, wantStatus: domain.COMPLETED},
		{
			name: "wind", taskTimeout: time.Second,
			simulation: Simulation{StageError: func(status string) string {
				if status == domain.INTRANSIT {
					return domain.STRONGWIND
				}
				return ""
			}},
			wantStatus: domain.FAILED, wantError: domain.STRONGWIND,
		},
		{
			name: "task timeout", taskTimeout: 10 * time.Millisecond,
			simulation: Simulation{LoadingDelay: time.Hour},
			wantStatus: domain.FAILED, wantError: context.DeadlineExceeded.Error(),
		},
		{
			name: "center timeout", taskTimeout: time.Hour, parentTimeout: 10 * time.Millisecond,
			simulation: Simulation{LoadingDelay: time.Hour},
			wantStatus: domain.CANCELED, wantError: context.DeadlineExceeded.Error(),
		},
		{
			name: "already canceled", taskTimeout: time.Second, cancelParent: true,
			wantStatus: domain.CANCELED, wantError: context.Canceled.Error(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := repository.NewDroneRepository()
			r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.parentTimeout > 0 {
				var cancelTimeout context.CancelFunc
				ctx, cancelTimeout = context.WithTimeout(ctx, tt.parentTimeout)
				defer cancelTimeout()
			}
			if tt.cancelParent {
				cancel()
			}
			result := execute(ctx, domain.Drone{ID: 1}, domain.Task{ID: 42, Timeout: tt.taskTimeout}, r, tt.simulation)
			if result.Status != tt.wantStatus || result.Error != tt.wantError {
				t.Fatalf("got %+v, want status=%q error=%q", result, tt.wantStatus, tt.wantError)
			}
			if result.TaskID != 42 || result.DroneID != 1 || result.Duration <= 0 {
				t.Fatalf("missing result details: %+v", result)
			}
			if got := r.Snapshot()[0]; got != (domain.Drone{ID: 1, Status: domain.IDLE, Error: tt.wantError}) {
				t.Fatalf("incorrect final drone state: %+v", got)
			}
		})
	}
}

func TestExecuteReportsRepositoryError(t *testing.T) {
	r := repository.NewDroneRepository()
	result := execute(context.Background(), domain.Drone{ID: 99}, domain.Task{ID: 42, Timeout: time.Second}, r, Simulation{})
	if result.Status != domain.FAILED || !strings.Contains(result.Error, "drone 99 not found") {
		t.Fatalf("repository failure must be reported: %+v", result)
	}
	if len(r.Snapshot()) != 0 {
		t.Fatal("failed execution must not create an unknown drone")
	}
}

func TestWorkerContinuesAfterDeliveryFailure(t *testing.T) {
	r := repository.NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
	jobs := make(chan domain.Task, 2)
	jobs <- domain.Task{ID: 1, Timeout: time.Second}
	jobs <- domain.Task{ID: 2, Timeout: time.Second}
	close(jobs)
	simulation := Simulation{StageError: func(status string) string {
		if status == domain.INTRANSIT && r.Snapshot()[0].TaskID == 1 {
			return domain.STRONGWIND
		}
		return ""
	}}
	results := collectWorkerResults(t, SpawnWorkers(context.Background(), jobs, r, simulation))
	if len(results) != 2 || results[0].Status != domain.FAILED || results[1].Status != domain.COMPLETED {
		t.Fatalf("worker did not continue after failed mission: %+v", results)
	}
	if drone := r.Snapshot()[0]; drone.Error != "" || drone.TaskID != 0 || drone.Status != domain.IDLE {
		t.Fatalf("successful mission must clear previous failure: %+v", drone)
	}
}

func TestWorkersReportCanceledForQueuedTasks(t *testing.T) {
	const count = 6
	r := repository.NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
	r.AddNewDrone(domain.Drone{ID: 2, Status: domain.IDLE})
	jobs := make(chan domain.Task, count)
	for i := range count {
		jobs <- domain.Task{ID: uint64(i + 1), Timeout: time.Second}
	}
	close(jobs)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results := collectWorkerResults(t, SpawnWorkers(ctx, jobs, r, Simulation{}))
	seen := make(map[uint64]bool)
	summary := domain.Summary{Accepted: count}
	for _, result := range results {
		if result.TaskID < 1 || result.TaskID > count || seen[result.TaskID] {
			t.Fatalf("unexpected or duplicate result: %+v", result)
		}
		seen[result.TaskID] = true
		if result.Status != domain.CANCELED || result.Error != context.Canceled.Error() {
			t.Fatalf("queued task must receive canceled result: %+v", result)
		}
		summary.Add(result)
	}
	if !summary.IsBalanced() {
		t.Fatalf("lost results after cancellation: %+v", summary)
	}
}

func TestWorkersCloseResultsWithoutJobs(t *testing.T) {
	r := repository.NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
	jobs := make(chan domain.Task)
	close(jobs)
	results := collectWorkerResults(t, SpawnWorkers(context.Background(), jobs, r, Simulation{}))
	if len(results) != 0 {
		t.Fatalf("got %d results without jobs", len(results))
	}
}

func collectWorkerResults(t *testing.T, ch <-chan domain.Result) []domain.Result {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var results []domain.Result
	for {
		select {
		case result, ok := <-ch:
			if !ok {
				return results
			}
			results = append(results, result)
		case <-timer.C:
			t.Fatal("workers did not close the result channel")
		}
	}
}
