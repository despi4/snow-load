package service

import (
	"context"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/despi4/snow-load/internal/domain"
	"github.com/despi4/snow-load/internal/repository"
)

var loadTypes = []string{
	domain.MEDICAL_KIT,
	domain.DOCUMENT,
	domain.FOOD_DELIVERY,
	domain.TOOL,
	domain.FRAGILE_GOODS,
}

var districts = []string{
	"Есиль", "Нура", "Алматы", "Сарыарка", "Байконур",
}

var astanaDistrictsAndStreets = map[string][]string{
	"Есиль": {
		"пр. Мангилик Ел",
		"ул. Достык",
		"ул. Кунаева",
		"ул. Сарайшык",
		"пр. Кабанбай батыра (левый берег)",
		"ул. Сыганак",
		"ул. Туркестан",
		"ул. Акмешит",
		"ул. Орынбор",
		"ул. Керей и Жанибек хандар",
	},
	"Нура": {
		"пр. Туран",
		"ул. Кабанбай батыра (район Нура)",
		"ул. Улы Дала",
		"ул. Хусейна бен Талала",
		"ул. Ерейментау",
		"Коргалжинское шоссе",
		"ул. Айтматова",
		"пр. Улы Дала",
	},
	"Алматы": {
		"пр. Тауелсиздик",
		"ул. Б. Момышулы",
		"пр. Кошкарбаева",
		"ул. Аманжолова",
		"ул. Нажимеденова",
		"ул. Калдаякова",
		"ул. Мустафина",
		"пр. Рахимжана Кошкарбаева",
	},
	"Сарыарка": {
		"пр. Сарыарка",
		"пр. Женис",
		"ул. Бейбитшилик",
		"ул. Кенесары",
		"ул. Жангельдина",
		"ул. Сейфуллина",
		"ул. Гоголя",
		"ул. Валиханова",
		"ул. Отырар",
	},
	"Байконур": {
		"ул. А. Бараева",
		"пр. Абая",
		"пр. Республики",
		"ул. Сейфуллина (район Байконур)",
		"ул. Пушкина",
		"ул. Ташенова",
		"ул. Янушкевича",
		"ул. Иманова",
		"ул. Жансугурова",
	},
}

// Counter generates monotonically increasing unique task IDs.
type Counter struct {
	seq atomic.Uint64
}

// Next returns the next unique ID.
func (c *Counter) Next() uint64 {
	return c.seq.Add(1)
}

func Generator(
	ctx context.Context,
	missions, workers int,
	queueSize int,
	droneStorage *repository.DroneRepository,
) <-chan domain.Task {
	// Подготавливаем всех дронов до возврата из функции.
	drones := make([]domain.Drone, workers)
	for i := range drones {
		drones[i] = domain.Drone{
			ID:     uint64(i + 1),
			Status: domain.IDLE,
		}

		droneStorage.AddNewDrone(drones[i])
	}

	tasks := make([]domain.Task, missions)
	var counter Counter

	for i, task := range tasks {
		task.ID = counter.Next()
		createTask(&task)
		tasks[i] = task
	}

	stopper := make(chan struct{})
	go Checker(tasks, stopper)

	<-stopper

	// razdelil

	jobs := make(chan domain.Task, queueSize)

	go func() {
		defer close(jobs)

		for _, task := range tasks {
			if ctx.Err() != nil {
				return
			}

			if task.Status == domain.REJECTED {
				continue
			}

			task.Status = domain.PENDING

			select {
			case <-ctx.Done():
				return
			case jobs <- task:
			}
		}
	}()

	return jobs
}

func Checker(tasks []domain.Task, s chan<- struct{}) {
	IDs := make(map[uint64]struct{})

	for i := range tasks {
		correctTask := true

		t := &tasks[i]

		if _, ok := IDs[t.ID]; ok {
			correctTask = false
		} else {
			IDs[t.ID] = struct{}{}
		}

		if t.ID == 0 {
			correctTask = false
		}
		if !isValidLoadType(t.LoadType) {
			correctTask = false
		}
		if strings.TrimSpace(t.District) == "" {
			correctTask = false
		}
		if strings.TrimSpace(t.ToAddress) == "" {
			correctTask = false
		}
		if t.Timeout <= 0 {
			correctTask = false
		}

		if !correctTask {
			t.Status = domain.REJECTED
		}
	}

	s <- struct{}{}
	close(s)
}

func isValidLoadType(loadType string) bool {
	switch loadType {
	case domain.MEDICAL_KIT, domain.BATTERY, domain.DOCUMENT, domain.FOOD_DELIVERY, domain.TOOL, domain.FRAGILE_GOODS:
		return true
	default:
		return false
	}
}

func createTask(task *domain.Task) {
	loadType := loadTypes[rand.IntN(len(loadTypes))]
	district := districts[rand.IntN(len(districts))]
	streets := astanaDistrictsAndStreets[district]
	street := streets[rand.IntN(len(streets))] + ", " + strconv.Itoa(rand.IntN(99)+1)
	ttl := time.Duration(rand.IntN(3)+1) * time.Second

	task.LoadType = loadType
	task.District = district
	task.ToAddress = street
	task.Timeout = ttl
}
