package main

import (
	"sync/atomic"
)

// Task represents an item of work that our CPU cores need to process.
type Task struct {
	ID               int
	MemoryFootprint  int // Features the ML model will use later
	ComplexityScore  int
	PredictedRuntime int // Filled in by our ML brain
}

// LockFreeDeque is the specialized line of work for each core.
type LockFreeDeque struct {
	tasks [1024]*Task // Fixed array capacity to keep it fast and in-memory
	head  int64       // Pushed/popped by the owner core
	tail  int64       // Stolen from by thief cores
}

// PushHead adds a task to the top of the queue. Only the OWNER calls this.
func (q *LockFreeDeque) PushHead(task *Task) {
	h := atomic.LoadInt64(&q.head)
	q.tasks[h%1024] = task
	atomic.StoreInt64(&q.head, h+1) // Safely advance the head pointer
}

// PopHead removes a task from the top. Only the OWNER calls this.
func (q *LockFreeDeque) PopHead() *Task {
	h := atomic.LoadInt64(&q.head) - 1
	atomic.StoreInt64(&q.head, h) // Speculatively claim the space

	t := atomic.LoadInt64(&q.tail)

	// Case 1: The line is completely empty. Undo the claim.
	if t > h {
		atomic.StoreInt64(&q.head, h+1)
		return nil
	}

	task := q.tasks[h%1024]

	// Case 2: Exactly ONE task left! The owner and a thief might fight over it.
	if t == h {
		// Use Compare-And-Swap (CAS) to see if we can claim it before a thief increments the tail pointer
		if !atomic.CompareAndSwapInt64(&q.tail, t, t+1) {
			// Thief won the race! Reset the head and return empty.
			atomic.StoreInt64(&q.head, h+1)
			return nil
		}
		// Owner won the race!
	}

	return task
}

// StealTail takes a task from the bottom. ONLY THIEVES call this.
func (q *LockFreeDeque) StealTail() *Task {
	for {
		t := atomic.LoadInt64(&q.tail)
		h := atomic.LoadInt64(&q.head)

		// Case 1: Nothing to steal.
		if t >= h {
			return nil
		}

		task := q.tasks[t%1024]

		// Case 2: Attempt to steal the bottom task.
		// "If the tail pointer is still 't', instantly advance it to 't+1'."
		if atomic.CompareAndSwapInt64(&q.tail, t, t+1) {
			return task // Steal successful!
		}
		// If CAS failed, another thief beat us to it. Loop and try again.
	}
}
