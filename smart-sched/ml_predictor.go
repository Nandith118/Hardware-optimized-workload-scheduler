package main

import (
	"fmt"
)

type UltraFastPredictor struct {
	weightMemInt int64
	weightOpsInt int64
	biasInt      int64
	thresholdInt int64
}

func NewUltraFastPredictor() *UltraFastPredictor {
	return &UltraFastPredictor{
		weightMemInt: 16224,
		weightOpsInt: -72,
		biasInt:      155,
		thresholdInt: 12000,
	}
}

func (p *UltraFastPredictor) IsHeavyTask(memoryMB float64, instructions float64) bool {
	memInt := int64(memoryMB)
	opsInt := int64(instructions)

	// linear regression math using pre-scaled weights
	predictedTimeScaled := (memInt * p.weightMemInt) + (opsInt * p.weightOpsInt) + p.biasInt

	// divide by 100 to scale back to real microseconds
	predictedDurationMicro := predictedTimeScaled / 100

	return predictedDurationMicro > p.thresholdInt
}

// BalanceAndRoute decides which core queue should take the task
func (p *UltraFastPredictor) BalanceAndRoute(task *Task, pool *WorkerPool) int {
	// cast values to float64 to pass into our predictor function
	isHeavy := p.IsHeavyTask(float64(task.MemoryFootprint), float64(task.ComplexityScore))

	// heavy tasks go to the last cores, light tasks go to first cores
	if isHeavy {
		return len(pool.Workers) - 1 // Route heavy tasks to the last worker core
	}

	// pick a core based on first available index
	return task.ID % (len(pool.Workers) - 1)
}

func (p *UltraFastPredictor) PrintWeights() {
	fmt.Printf("Predictor Weights -> Mem: %d, Ops: %d, Bias: %d\n",
		p.weightMemInt, p.weightOpsInt, p.biasInt)
}
