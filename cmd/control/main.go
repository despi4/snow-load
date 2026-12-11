package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/despi4/snow-load/internal/service"
)

func main() {
	drones := flag.Int("drones", 4, "Количество дронов")
	missions := flag.Int("missions", 30, "Количество заданий")
	queue := flag.Int("queue", 4, "Размер очереди")
	timeout := flag.Duration("timeout", 10*time.Second, "Общее время работы")

	flag.Parse()

	if *drones <= 0 || *missions < 0 || *queue < 0 || *timeout <= 0 {
		log.Fatal("Некорректные параметры запуска")
	}

	checker(*drones, *queue)

	fmt.Println("Дроны:", *drones)
	fmt.Println("Задания:", *missions)
	fmt.Println("Очередь:", *queue)
	fmt.Println("Timeout:", *timeout)

	signalNotifyCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(signalNotifyCtx, *timeout)
	defer cancel()

	go func(ctx context.Context) {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Printf("Работа дронов остановлена, причина: %v", ctx.Err())
				return
			case <-ticker.C:
				log.Println("Работаем дальше")
			}
		}
	}(ctx)

	tasks, workers := service.Generator(ctx, *missions, *drones)
	result := service.SpawnWorkers(ctx, tasks, workers)

	for _, worker := range workers {
		fmt.Println(worker)
	}

	for r := range result {
		fmt.Println(r)
	}
}

func checker(droneCount, queue int) {
	if droneCount < 1 {
		log.Fatal("zero drones")
	}

	if droneCount < queue {
		log.Fatal("queue more than drones")
	}
}
