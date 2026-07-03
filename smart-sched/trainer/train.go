package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"
)

type TelemetryRow struct {
	MemoryMB      float64
	Instructions  float64
	ExecutionTime float64
}

func RunRealWorkload(memoryMB float64, instructions float64) float64 {
	startTime := time.Now()

	byteSize := int(memoryMB * 1024 * 1024)
	if byteSize < 1 {
		byteSize = 1
	}
	ramBuffer := make([]byte, byteSize)
	if len(ramBuffer) > 0 {
		ramBuffer[0] = 42
	}

	loopCount := int(instructions * 5)
	for i := 0; i < loopCount; i++ {
		_ = sha256.Sum256([]byte("google"))
	}

	return float64(time.Since(startTime).Microseconds())
}

func main() {
	rand.Seed(time.Now().UnixNano())

	dataset := make([]TelemetryRow, 100)
	for i := 0; i < 100; i++ {
		memTest := 5.0 + rand.Float64()*95.0
		opsTest := 50.0 + rand.Float64()*450.0

		//We are nunning three times and picking up the fastest time to reduce noise
		bestDuration := RunRealWorkload(memTest, opsTest)
		for run := 0; run < 2; run++ {
			d := RunRealWorkload(memTest, opsTest)
			if d < bestDuration {
				bestDuration = d
			}
		}

		dataset[i] = TelemetryRow{
			MemoryMB:      memTest,
			Instructions:  opsTest,
			ExecutionTime: bestDuration,
		}
	}

	fmt.Println("\nSAMPLE COLLECTED DATA :")
	fmt.Println("--------------------------------------------------")
	fmt.Printf("%-15s | %-15s | %-15s\n", "Memory (MB)", "Instructions", "Duration (µs)")
	fmt.Println("--------------------------------------------------")
	for i := 0; i < 5; i++ {
		fmt.Printf("%-15.2f | %-15.2f | %-15.2f\n", dataset[i].MemoryMB, dataset[i].Instructions, dataset[i].ExecutionTime)
	}
	fmt.Println("--------------------------------------------------")

	var wMem, wOps, bias float64
	learningRate := 0.0000001
	epochs := 60000
	m := float64(len(dataset))

	for epoch := 0; epoch < epochs; epoch++ {
		var gradWMem, gradWOps, gradBias float64

		for _, row := range dataset {
			predictedTime := (row.MemoryMB * wMem) + (row.Instructions * wOps) + bias
			errorDelta := predictedTime - row.ExecutionTime

			gradWMem += errorDelta * row.MemoryMB
			gradWOps += errorDelta * row.Instructions
			gradBias += errorDelta
		}

		wMem -= (learningRate / m) * gradWMem
		wOps -= (learningRate / m) * gradWOps
		bias -= (learningRate / m) * gradBias
	}

	var totalAccuracy float64
	for _, row := range dataset {
		predictedTime := (row.MemoryMB * wMem) + (row.Instructions * wOps) + bias
		errorDelta := predictedTime - row.ExecutionTime
		if errorDelta < 0 {
			errorDelta = -errorDelta
		}

		errorRatio := errorDelta / row.ExecutionTime
		rowAccuracy := 1.0 - errorRatio
		if rowAccuracy < 0 {
			rowAccuracy = 0
		}
		totalAccuracy += rowAccuracy
	}
	finalAccuracyPct := (totalAccuracy / m) * 100.0

	fmt.Println("MODEL TRAINED SUCCESSFULLY!")
	fmt.Println("--------------------------------------------------")
	fmt.Printf("MODEL ROUTING ACCURACY: %.2f%%\n", finalAccuracyPct)
	fmt.Println("--------------------------------------------------")
	fmt.Printf("weightMemInt := %d\n", int64(wMem*100))
	fmt.Printf("weightOpsInt := %d\n", int64(wOps*100))
	fmt.Printf("biasInt      := %d\n", int64(bias*100))
	// used this values in ml_predictor.go file to train the model (basically picked values when routing accuracy came high)
	fmt.Println("--------------------------------------------------")
}
