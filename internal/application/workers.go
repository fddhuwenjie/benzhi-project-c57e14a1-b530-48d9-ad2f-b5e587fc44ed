package application

import (
	"context"
	"sync"
)

type job struct {
	run  func()
	done chan struct{}
}
type caseWorker struct{ queue chan job }
type coordinator struct {
	mu      sync.Mutex
	workers map[string]*caseWorker
}

func newCoordinator() *coordinator { return &coordinator{workers: map[string]*caseWorker{}} }
func (c *coordinator) worker(id string) *caseWorker {
	c.mu.Lock()
	defer c.mu.Unlock()
	if w := c.workers[id]; w != nil {
		return w
	}
	w := &caseWorker{queue: make(chan job, 32)}
	c.workers[id] = w
	go func() {
		for j := range w.queue {
			j.run()
			close(j.done)
		}
	}()
	return w
}
func (c *coordinator) do(id string, fn func()) {
	j := job{run: fn, done: make(chan struct{})}
	c.worker(id).queue <- j
	<-j.done
}
func (c *coordinator) doContext(ctx context.Context, id string, fn func()) {
	_ = ctx
	c.do(id, fn)
}
func (c *coordinator) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, w := range c.workers {
		close(w.queue)
	}
	c.workers = map[string]*caseWorker{}
}
