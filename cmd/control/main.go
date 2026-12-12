package main

import (
	"context"
	"errors"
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

	if signalNotifyCtx.Err() != nil {
		return
	}

	const previewHTML = "work/pixel-drone-city.html"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if _, err := os.Stat(previewHTML); err == nil {
			http.ServeFile(w, r, previewHTML)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Получено результатов: %d\n", received.Load())
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	var srvWG sync.WaitGroup
	srvWG.Add(1)
	go func() {
		defer srvWG.Done()
		<-signalNotifyCtx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Ошибка остановки HTTP-сервера: %v", err)
		}
	}()

	fmt.Println("HTTP-сервер запущен на http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		stop()
		srvWG.Wait()
		log.Fatal(err)
	}
	srvWG.Wait()
}
