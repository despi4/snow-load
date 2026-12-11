package service

import (
	"context"
	"math/rand/v2"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/despi4/snow-load/internal/domain"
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

// Generator creates taskCount randomized tasks and streams them over the returned channel.
// The returned channel is closed once all tasks are sent or ctx is canceled.
func Generator(ctx context.Context, missions, workers int) (<-chan domain.Task, []domain.Drone) {
	tasks := make(chan domain.Task)
	var drones []domain.Drone

	go func() {
		var counter Counter

		for range missions {
			var task domain.Task

			task.ID = counter.Next()

			createTask(&task)

			tasks <- task
		}
	}()

	go func() {
		drones = make([]domain.Drone, workers)

		for i := range drones {
			drones[i] = domain.Drone{
				ID:     uint64(i + 1),
				Status: domain.IDLE,
			}
		}
	}()

	return tasks, drones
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
	task.Status = domain.PENDING
	task.Timeout = ttl
}
