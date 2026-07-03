package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("INITIALIZING SMART-SCHED ENGINE")

	// initialize our ML brain
	predictor := NewUltraFastPredictor()

	// start 4 simulated CPU cores
	numCores := 4
	pool := &WorkerPool{
		Workers: make([]*Worker, numCores),
	}

	for i := 0; i < numCores; i++ {
		pool.Workers[i] = &Worker{
			ID: i,
			Queue: &LockFreeDeque{
				head: 0,
				tail: 0,
			},
		}
		// start each core on its own independent background thread
		go pool.Workers[i].Start(pool)
	}

	time.Sleep(50 * time.Millisecond)
	fmt.Println("\nFLOODING SYSTEM WITH SIMULATED TRAFFIC")

	//generating 50 random tasks coming from applications
	for i := 1; i <= 50; i++ {
		//randomly create short tasks and occasional heavy tasks
		mem := rand.Intn(1000) //memory footprint up to 1000 bytes
		comp := rand.Intn(25)  //complexity scale up to 25 loops

		task := &Task{
			ID:              i,
			MemoryFootprint: mem,
			ComplexityScore: comp,
		}

		// Use the ML brain to predict runtime and pick the ideal queue index
		targetCoreID := predictor.BalanceAndRoute(task, pool)

		// Drop the task onto the head of that core's queue
		pool.Workers[targetCoreID].Queue.PushHead(task)

		time.Sleep(10 * time.Millisecond)
	}

	// Let the simulation run for a few seconds so we can watch work-stealing happen live!
	time.Sleep(2 * time.Second)
	fmt.Println("\nALL TASKS ARE DONE SUCCESFULLY")
}
