package main

import (
	"sync"
	"testing"
)

//normal way (using floats and mutex Locks) 

type NormalPredictor struct {
	wMem  float64
	wOps  float64
	bias  float64
	limit float64
}

func (p *NormalPredictor) IsHeavy(mem float64, ops float64) bool {
	return (mem*p.wMem)+(ops*p.wOps)+p.bias > p.limit
}

type NormalQueue struct {
	mu   sync.Mutex
	data []int
}

func (q *NormalQueue) Push(id int) {
	q.mu.Lock()
	q.data = append(q.data, id)
	q.mu.Unlock()
}

func BenchmarkNormalWay(b *testing.B) {
	pred := &NormalPredictor{wMem: 162.24, wOps: -0.72, bias: 1.55, limit: 12000.0}
	queue := &NormalQueue{data: make([]int, 0)}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if pred.IsHeavy(500.0, 12.0) {
			queue.Push(i)
		} else {
			queue.Push(i)
		}
	}
}

func BenchmarkOurWay(b *testing.B) {
	pred := NewUltraFastPredictor()
	deque := &LockFreeDeque{head: 0, tail: 0}
	task := &Task{ID: 1, MemoryFootprint: 500, ComplexityScore: 12}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if pred.IsHeavyTask(float64(task.MemoryFootprint), float64(task.ComplexityScore)) {
			deque.PushHead(task)
		} else {
			deque.PushHead(task)
		}
	}
}
