package repository

import (
	"fmt"
	"sync"

	"github.com/despi4/snow-load/internal/domain"
)

type DroneRepository struct {
	drones map[uint64]domain.Drone
	mu     sync.Mutex
}

func NewDroneRepository() *DroneRepository {
	return &DroneRepository{
		drones: make(map[uint64]domain.Drone),
	}
}

func (r *DroneRepository) AddNewDrone(drone domain.Drone) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.drones[drone.ID] = drone
}

func (r *DroneRepository) ChangeInfo(drone domain.Drone) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.drones[drone.ID]; !exists {
		return fmt.Errorf("drone %d not found", drone.ID)
	}

	r.drones[drone.ID] = drone
	return nil
}

func (r *DroneRepository) Snapshot() []domain.Drone {
	r.mu.Lock()
	defer r.mu.Unlock()
	var drones []domain.Drone

	for _, v := range r.drones {
		drones = append(drones, v)
	}

	return drones
}
