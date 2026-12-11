package service

import (
	"context"
	"testing"
	"time"

	"github.com/despi4/snow-load/internal/domain"
)

func TestExecuteOutcome(t *testing.T) {
	tests := []struct {
		name          string
		taskTimeout   time.Duration
		parentTimeout time.Duration
		cancelParent  bool
		wantStatus    string
		wantError     string
	}{
		{
			name:        "completed",
			taskTimeout: time.Second,
			wantStatus:  domain.COMPLETED,
		},
		{
			name:        "task timeout",
			taskTimeout: 10 * time.Millisecond,
			wantStatus:  domain.FAILED,
			wantError:   context.DeadlineExceeded.Error(),
		},
		{
			name:          "center timeout",
			taskTimeout:   time.Second,
			parentTimeout: 10 * time.Millisecond,
			wantStatus:    domain.CANCELED,
			wantError:     context.DeadlineExceeded.Error(),
		},
		{
			name:         "center already canceled",
			taskTimeout:  time.Second,
			cancelParent: true,
			wantStatus:   domain.CANCELED,
			wantError:    context.Canceled.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

			result := execute(ctx, &domain.Drone{ID: 7}, domain.Task{
				ID:      42,
				Timeout: tt.taskTimeout,
			})

			if result.TaskID != 42 || result.DroneID != 7 {
				t.Fatalf("incorrect result IDs: %+v", result)
			}
			if result.Status != tt.wantStatus || result.Error != tt.wantError {
				t.Fatalf("got status=%q error=%q, want status=%q error=%q",
					result.Status, result.Error, tt.wantStatus, tt.wantError)
			}
			if result.Duration <= 0 {
				t.Fatalf("duration must be recorded for every outcome: %+v", result)
			}
		})
	}
}

func TestWorkerContinuesAfterTaskTimeout(t *testing.T) {
	jobs := make(chan domain.Task, 2)
	jobs <- domain.Task{ID: 1, Timeout: 10 * time.Millisecond}
	jobs <- domain.Task{ID: 2, Timeout: time.Second}
	close(jobs)

	results := collectWorkerResults(t, SpawnWorkers(context.Background(), jobs, []domain.Drone{{ID: 1}}))
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].TaskID != 1 || results[0].Status != domain.FAILED {
		t.Fatalf("first task must time out: %+v", results[0])
	}
	if results[1].TaskID != 2 || results[1].Status != domain.COMPLETED {
		t.Fatalf("second task must complete after first task times out: %+v", results[1])
	}
}

func TestWorkersReportCanceledForQueuedTasks(t *testing.T) {
	const count = 6
	jobs := make(chan domain.Task, count)
	for i := range count {
		jobs <- domain.Task{ID: uint64(i + 1), Timeout: time.Second}
	}
	close(jobs)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results := collectWorkerResults(t, SpawnWorkers(ctx, jobs, []domain.Drone{{ID: 1}, {ID: 2}}))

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
	jobs := make(chan domain.Task)
	close(jobs)
	results := collectWorkerResults(t, SpawnWorkers(context.Background(), jobs, []domain.Drone{{ID: 1}}))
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
