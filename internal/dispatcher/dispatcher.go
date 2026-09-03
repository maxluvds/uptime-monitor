package dispatcher

import (
	"context"
	"fmt"
	"new-uptime-monitor/internal/domain"
	"new-uptime-monitor/internal/repository"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Dispatcher struct {
	targetRepo repository.TargetRepository
	jobChan    chan Job
	workers    []*Worker
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	tickers    map[uuid.UUID]*time.Ticker
	tickersMu  sync.RWMutex
	checkFunc  func(ctx context.Context, targetID uuid.UUID, url string) error
}

func NewDispatcher(
	workerCount int,
	targetRepo repository.TargetRepository,
	checkFunc func(ctx context.Context, targetID uuid.UUID, url string) error,
) *Dispatcher {
	ctx, cancel := context.WithCancel(context.Background())

	d := &Dispatcher{
		targetRepo: targetRepo,
		jobChan:    make(chan Job, 100), // Буфер 100 задач
		tickers:    make(map[uuid.UUID]*time.Ticker),
		ctx:        ctx,
		cancel:     cancel,
		checkFunc:  checkFunc,
	}

	for i := 0; i < workerCount; i++ {
		worker := NewWorker(i+1, d.jobChan, checkFunc, &d.wg, ctx)
		d.workers = append(d.workers, worker)
	}

	return d
}

func (d *Dispatcher) Start(ctx context.Context) error {
	for _, worker := range d.workers {
		d.wg.Add(1)
		go worker.Start()
	}

	targets, err := d.targetRepo.GetActive(ctx)
	if err != nil {
		return err
	}

	fmt.Printf("Loaded %d active targets\n", len(targets))

	for _, target := range targets {
		d.AddTarget(target)
	}

	return nil
}

func (d *Dispatcher) AddTarget(target *domain.Target) {
	d.tickersMu.Lock()
	defer d.tickersMu.Unlock()

	if ticker, exists := d.tickers[target.ID]; exists {
		ticker.Stop()
		delete(d.tickers, target.ID)
	}

	interval := time.Duration(target.Interval) * time.Second
	ticker := time.NewTicker(interval)

	d.tickers[target.ID] = ticker

	go func(t *domain.Target, tk *time.Ticker) {
		d.jobChan <- Job{TargetID: t.ID, URL: t.URL}
		fmt.Printf("Started ticker for %s (interval: %ds)\n", t.Name, t.Interval)

		for {
			select {
			case <-tk.C:
				select {
				case d.jobChan <- Job{TargetID: t.ID, URL: t.URL}:
				default:
					fmt.Printf("WARNING: Job queue full, dropping check for %s\n", t.Name)
				}
			case <-d.ctx.Done():
				fmt.Printf("Stopping ticker for %s\n", t.Name)
				return
			}
		}
	}(target, ticker)
}

func (d *Dispatcher) RemoveTarget(targetID uuid.UUID) {
	d.tickersMu.Lock()
	defer d.tickersMu.Unlock()

	if ticker, exists := d.tickers[targetID]; exists {
		ticker.Stop()
		delete(d.tickers, targetID)
		fmt.Printf("Removed ticker for target %s\n", targetID)
	}
}

func (d *Dispatcher) Stop() {
	fmt.Println("Stopping dispatcher...")

	d.cancel()

	d.tickersMu.Lock()
	for id, ticker := range d.tickers {
		ticker.Stop()
		delete(d.tickers, id)
	}
	d.tickersMu.Unlock()

	close(d.jobChan)

	d.wg.Wait()
	fmt.Println("Dispatcher stopped")
}
