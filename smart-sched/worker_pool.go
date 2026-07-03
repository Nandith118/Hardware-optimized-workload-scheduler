package main

import (
	"fmt"
	"math/rand"
	"time"
)

// worker represents one of our simulated CPU cores.
type Worker struct {
	ID    int
	Queue *LockFreeDeque
}

// workerPool manages the collection of all CPU cores.
type WorkerPool struct {
	Workers []*Worker
}

// StartWorker core Loop.This runs continuously on its own separate thread.
func (w *Worker) Start(pool *WorkerPool) {
	fmt.Printf("[Core %d] Initialized and online.\n", w.ID)

	for {
		//try to pull a task from the top of its OWN local queue
		task := w.Queue.PopHead()

		//if its own queue is empty, it becomes a "thief" and tries to steal
		if task == nil {
			task = w.stealWork(pool)
		}

		//if it found a task (either owned or stolen), run it!
		if task != nil {
			w.execute(task)
		} else {
			//no tasks anywhere in the system. Rest the CPU chip momentarily.
			time.Sleep(1 * time.Millisecond)
		}
	}
}

// stealWork picks a random core and tries to grab a task from the bottom of its queue.
func (w *Worker) stealWork(pool *WorkerPool) *Task {
	numWorkers := len(pool.Workers)
	if numWorkers <= 1 {
		return nil
	}

	// pick a random target core that isn't ourselves
	targetIdx := rand.Intn(numWorkers)
	if targetIdx == w.ID {
		// shift to the next neighbor to avoid self-theft
		targetIdx = (targetIdx + 1) % numWorkers
	}

	victim := pool.Workers[targetIdx]

	// execute our lock-free StealTail operation
	stolenTask := victim.Queue.StealTail()
	if stolenTask != nil {
		fmt.Printf("[Core %d] STOLE Task %d from Core %d's Tail!\n", w.ID, stolenTask.ID, victim.ID)
		return stolenTask
	}

	return nil
}

// execute simulates the actual CPU computation processing time.
func (w *Worker) execute(t *Task) {
	// simulate the processing delay based on the ML-predicted complexity score
	// (divided down to microseconds so the simulation runs fast)
	simulatedDuration := time.Duration(t.ComplexityScore) * time.Microsecond
	time.Sleep(simulatedDuration)
}
