package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/despi4/snow-load/internal/repository"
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

	fmt.Println("Дроны:", *drones)
	fmt.Println("Задания:", *missions)
	fmt.Println("Очередь:", *queue)
	fmt.Println("Timeout:", *timeout)

	signalNotifyCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(signalNotifyCtx, *timeout)
	defer cancel()

	storage := repository.NewDroneRepository()
	tasks := service.Generator(ctx, *missions, *drones, *queue, storage)
	result := service.SpawnWorkers(ctx, tasks, storage, service.DefaultSimulation())

	var received atomic.Uint64
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	var monitorWG sync.WaitGroup
	monitorWG.Add(1)
	go func() {
		defer monitorWG.Done()
		monitor(monitorCtx, storage, &received, time.Second, os.Stdout)
	}()

	for r := range result {
		received.Add(1)
		fmt.Println(r)
	}

	stopMonitor()
	monitorWG.Wait()
	fmt.Printf("Получено результатов: %d\n", received.Load())

	handler := http.HandlerFunc()

	http.ListenAndServe(":8080", "")
}
