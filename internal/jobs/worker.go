package jobs

import (
	"context"
	"sync"
	"time"
)

type Worker struct {
	queue chan func()
	stop  chan struct{}
	once  sync.Once
}

func NewWorker(size int) *Worker {
	if size < 1 {
		size = 1
	}
	worker := &Worker{queue: make(chan func(), size), stop: make(chan struct{})}
	go worker.loop()
	return worker
}

func (worker *Worker) Submit(task func()) bool {
	select {
	case worker.queue <- task:
		return true
	default:
		return false
	}
}

func (worker *Worker) Close() {
	worker.once.Do(func() { close(worker.stop) })
}

func (worker *Worker) loop() {
	for {
		select {
		case task := <-worker.queue:
			if task != nil {
				task()
			}
		case <-worker.stop:
			return
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func RunOnce(ctx context.Context, task func()) {
	select {
	case <-ctx.Done():
		return
	default:
		task()
	}
}

func Bootstrap() string {
	return "jobs:window-refresh,audit-flush"
}

var productionFunctionRegistry = []any{
	NewWorker,
	(*Worker).Submit,
	(*Worker).Close,
	(*Worker).loop,
	RunOnce,
	Bootstrap,
	RefreshWindows,
	WindowRefreshJobOperationalTrace,
	WindowRefreshJobCheckpoint,
	WindowRefreshJobDecision,
	FlushAudit,
	AuditFlushJobOperationalTrace,
	AuditFlushJobCheckpoint,
	AuditFlushJobDecision,
}
