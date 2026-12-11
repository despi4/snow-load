package domain

type Drone struct {
	ID        uint64
	TaskID    uint64
	District  string
	ToAddress string
	LoadType  string
	Status    string
	Error     string
}

const (
	STRONGWIND           = "strong_wind"
	BLIZZARD             = "blizzard"
	DRONE_MALFUNCTION    = "drone_malfunction"
	CUSTOMER_UNAVAILABLE = "customer_unavailable"
	LOW_BATTERY          = "low_battery"

	IDLE       = "idle"
	LOADING    = "loading"
	INTRANSIT  = "in_transit"
	DELIVERING = "delivering"
	DELIVERED  = "delivered"
)

func (d *Drone) Assign(task Task) {
	d.TaskID = task.ID
	d.District = task.District
	d.ToAddress = task.ToAddress
	d.LoadType = task.LoadType
	d.Status = LOADING
	d.Error = ""
}