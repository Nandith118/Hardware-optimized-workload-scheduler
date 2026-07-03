# hardware-optimized-workload-scheduler

A low-latency task scheduler built from scratch in Go, engineered to eliminate the two biggest sources of scheduling overhead: floating-point prediction cost and mutex lock contention.

By replacing floating-point workload prediction with a hardware-calibrated integer model, and replacing mutex-based queues with a lock-free work-stealing deque, this scheduler achieves a **2.7x reduction** in prediction overhead and a **1.5x reduction** in queue synchronization overhead, validated with Go's native benchmarking suite.

## Why This Exists

Most task schedulers pay two hidden performance taxes:

1. **Floating-point tax**: workload classification models typically run on floats, which are slower for a CPU to crunch than integers.
2. **Lock contention tax**: shared task queues are usually protected by mutexes, which pause and context-switch threads instead of letting them keep working.

This project removes both taxes by design, not by micro-optimization after the fact.

## Architecture

### 1. Hardware-Calibrated Integer Prediction
Instead of running the workload-classification model on floating-point weights, the model's weights are pre-scaled and converted to integers at training time. At inference time, every scheduling decision runs entirely in the CPU's integer registers, with no floating-point unit involved.

### 2. Lock-Free Work-Stealing Deque
Each CPU core owns its own double-ended queue (deque) of tasks. The scheduling protocol works as follows:

- **Owner core:** pops its own tasks from the **top** of its deque. This is the fast, uncontended path, since only the owner ever touches the top.
- **Idle thief core:** when a core runs out of work, it steals a task from another core's deque by popping from the **bottom** instead. Because owners work from the top and thieves work from the bottom, the two sides only collide when the deque is down to its last item.
- **Compare and swap (CAS) on contention:** when exactly one task remains and both the owner and a thief try to claim it simultaneously, the deque uses an atomic CAS operation (`sync/atomic`) to decide the winner. The loser simply retries or looks elsewhere, and no thread ever blocks or sleeps waiting for a lock.

This gives the scheduler two properties at once: near zero overhead on the common case (a core popping its own work), and full thread safety on the rare contended case, without ever paying for OS level mutex locking.

## Benchmark Results

Benchmarked on a 13th Gen Intel Core i7-1355U (12 logical threads), using Go's built in benchmarking framework, averaged over tens of millions of iterations per test.

![Benchmark Results](./benchmark_results.png)

| Component | Strategy | Time / Operation | Improvement |
|---|---|---|---|
| Workload Prediction | Traditional floating-point | 53.52 ns/op | baseline |
| Workload Prediction | **Integer scaled (this project)** | **19.28 ns/op** | **~2.7x faster** |
| Queue Synchronization | Standard `sync.Mutex` | 23.00 ns/op | baseline |
| Queue Synchronization | **Lock free CAS (this project)** | **14.84 ns/op** | **~1.5x faster** |

<img width="943" height="320" alt="WhatsApp Image 2026-07-03 at 8 25 04 PM" src="https://github.com/user-attachments/assets/9280eeb9-9fc7-4402-bf87-366c8cf025cf" />

**Takeaway:** Under simulated concurrent traffic, single task scheduling overhead dropped from 53.52 ns to 19.28 ns per decision, a measurable, reproducible speedup with zero correctness regressions (all benchmarks pass with no deadlocks or race conditions).

## Tech Stack

- **Language:** Go
- **Concurrency:** `sync/atomic` (lock free CAS primitives)
- **Testing:** Go's native `testing` package (`go test -bench`)
- **Design principles:** Zero allocation hot paths, integer only inference, top/bottom split deque access

## How to Run the Benchmarks

```
git clone https://github.com/<your-username>/hardware-optimized-workload-scheduler.git
cd hardware-optimized-workload-scheduler
go test -bench="." -run="^$"
```

On Windows PowerShell, quote the flags exactly as shown. Unquoted regex characters like `^$` can get swallowed by the shell.

## Key Engineering Decisions

- Chose integer math over floats specifically to avoid FPU latency in a hot path called on every scheduling decision.
- Split deque access by direction (owner pops top, thief pops bottom) so the common case never contends, and reserved CAS exclusively for the rare last item race, avoiding the cost of synchronization on every single operation.
- Chose atomic CAS over mutexes for that contended case to avoid OS level thread parking, which is expensive relative to the nanosecond scale work being protected.
- Validated every optimization with reproducible benchmarks rather than assuming a hardware level change would help. The numbers above are the actual measured deltas, not estimates.
