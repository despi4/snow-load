package main

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/despi4/snow-load/internal/domain"
	"github.com/despi4/snow-load/internal/repository"
)

type monitorOutput struct {
	bytes.Buffer
	written chan struct{}
	once    sync.Once
}

func (w *monitorOutput) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	w.once.Do(func() { close(w.written) })
	return n, err
}

func TestMonitorReportsStateAndStops(t *testing.T) {
	r := repository.NewDroneRepository()
	r.AddNewDrone(domain.Drone{ID: 2, TaskID: 42, Status: domain.INTRANSIT})
	r.AddNewDrone(domain.Drone{ID: 1, Status: domain.IDLE})
	var received atomic.Uint64
	received.Store(3)
	out := &monitorOutput{written: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		monitor(ctx, r, &received, time.Millisecond, out)
	}()
	select {
	case <-out.written:
	case <-time.After(time.Second):
		t.Fatal("monitor did not report state")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("monitor did not stop after cancellation")
	}
	report := out.String()
	if !strings.Contains(report, "получено результатов 3") || !strings.Contains(report, "Дрон 2: in_transit, задание=42") {
		t.Fatalf("missing progress or current mission: %s", report)
	}
	if strings.Index(report, "Дрон 1:") > strings.Index(report, "Дрон 2:") {
		t.Fatalf("drone output must be ordered by ID: %s", report)
	}
}

func TestMonitorStopsBeforeFirstTick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	var received atomic.Uint64
	done := make(chan struct{})
	go func() {
		defer close(done)
		monitor(ctx, repository.NewDroneRepository(), &received, time.Hour, &out)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("monitor must not wait for the next tick to stop")
	}
	if out.Len() != 0 {
		t.Fatalf("canceled monitor produced output: %s", out.String())
	}
}
