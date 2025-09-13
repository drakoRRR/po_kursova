package workerpool

import "sync"

type Task func()

type WorkerPool struct {
	tasks chan Task
	wg    sync.WaitGroup
}

func New(size int) *WorkerPool {
	pool := &WorkerPool{
		tasks: make(chan Task),
	}
	for i := 0; i < size; i++ {
		go pool.worker()
	}
	return pool
}

func (p *WorkerPool) worker() {
	for task := range p.tasks {
		task()
		p.wg.Done()
	}
}

func (p *WorkerPool) Submit(task Task) {
	p.wg.Add(1)
	p.tasks <- task
}

func (p *WorkerPool) Wait() {
	p.wg.Wait()
}

func (p *WorkerPool) Stop() {
	close(p.tasks)
}
