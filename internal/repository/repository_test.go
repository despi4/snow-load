package repository

import (
	"sync"
	"testing"

	"github.com/despi4/snow-load/internal/domain"
)

func TestChangeInfoReplacesAndClearsState(t *testing.T) {
	r := NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE, Error: "old error"})
	busy := domain.Drone{
		ID: 1, TaskID: 42, Status: domain.INTRANSIT,
		District: "Есиль", ToAddress: "Достык, 10", LoadType: domain.MEDICAL_KIT,
	}
	if err := r.ChangeInfo(busy); err != nil {
		t.Fatal(err)
	}
	if got := r.Snapshot()[0]; got != busy {
		t.Fatalf("got %+v, want %+v", got, busy)
	}
	idle := domain.Drone{ID: 1, Status: domain.IDLE}
	if err := r.ChangeInfo(idle); err != nil {
		t.Fatal(err)
	}
	if got := r.Snapshot()[0]; got != idle {
		t.Fatalf("previous mission fields were not cleared: %+v", got)
	}
}

func TestChangeInfoRejectsUnknownDrone(t *testing.T) {
	r := NewDroneRepository()
	if err := r.ChangeInfo(domain.Drone{ID: 99, Status: domain.LOADING}); err == nil {
		t.Fatal("expected an error for an unknown drone")
	}
	if len(r.Snapshot()) != 0 {
		t.Fatal("updating an unknown drone must not create a record")
	}
}

func TestSnapshotIsIndependent(t *testing.T) {
	r := NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
	snapshot := r.Snapshot()
	snapshot[0].Status = domain.LOADING
	if r.Snapshot()[0].Status != domain.IDLE {
		t.Fatal("changing a snapshot must not change the repository")
	}
}

func TestConcurrentUpdatesAndSnapshots(t *testing.T) {
	r := NewDroneRepository()
	var wg sync.WaitGroup
	for id := uint64(1); id <= 4; id++ {
		r.AddNewDrone(domain.Drone{ID: id, Status: domain.IDLE})
		wg.Add(1)
		go func() {
			defer wg.Done()
			for mission := uint64(1); mission <= 100; mission++ {
				if err := r.ChangeInfo(domain.Drone{ID: id, TaskID: mission, Status: domain.LOADING}); err != nil {
					t.Error(err)
					return
				}
				r.Snapshot()
			}
		}()
	}
	wg.Wait()
	for _, drone := range r.Snapshot() {
		if drone.TaskID != 100 {
			t.Fatalf("lost state update: %+v", drone)
		}
	}
}
