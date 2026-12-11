package main

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/despi4/snow-load/internal/repository"
)

func monitor(ctx context.Context, storage *repository.DroneRepository, received *atomic.Uint64, interval time.Duration, out io.Writer) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			drones := storage.Snapshot()
			sort.Slice(drones, func(i, j int) bool { return drones[i].ID < drones[j].ID })

			var report strings.Builder
			fmt.Fprintf(&report, "Мониторинг: получено результатов %d\n", received.Load())
			for _, drone := range drones {
				fmt.Fprintf(&report, "Дрон %d: %s, задание=%d, адрес=%q, ошибка=%q\n",
					drone.ID, drone.Status, drone.TaskID, drone.ToAddress, drone.Error)
			}
			fmt.Fprint(out, report.String())
		}
	}
}
