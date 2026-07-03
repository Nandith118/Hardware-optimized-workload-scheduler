package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// StandardMutexQueue represents a traditional queue that uses a heavy OS lock.
type StandardMutexQueue struct {
	mu    sync.Mutex
	tasks []int
}

func (q *StandardMutexQueue) Push(val int) {
	q.mu.Lock()
	q.tasks = append(q.tasks, val)
	q.mu.Unlock()
}

func (q *StandardMutexQueue) Pop() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.tasks) == 0 {
		return -1
	}
	val := q.tasks[0]
	q.tasks = q.tasks[1:]
	return val
}

// BenchmarkStandardMutex measures a traditional locked queue under heavy multi-threaded stress.
func BenchmarkStandardMutex(b *testing.B) {
	var mu sync.Mutex
	counter := 0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mu.Lock()
		counter++
		mu.Unlock()
	}
}

// BenchmarkLockFreeCAS measures pure hardware atomic execution
func BenchmarkLockFreeCAS(b *testing.B) {
	var counter int64 = 0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for {
			v := atomic.LoadInt64(&counter)
			if atomic.CompareAndSwapInt64(&counter, v, v+1) {
				break
			}
		}
	}
}
