package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates a slice of random positive integers.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	result := make([]int, size)
	for i := 0; i < size; i++ {
		result[i] = rand.Intn(1_000_000) + 1
	}
	return result
}

// maximum returns the maximum value in a slice.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for _, v := range data[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// maxChunks finds the maximum value by splitting the slice into chunks and processing each in a goroutine.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	chunkMaxs := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(chunk []int, index int) {
			defer wg.Done()
			chunkMaxs[index] = maximum(chunk)
		}(data[start:end], i)
	}

	wg.Wait()

	return maximum(chunkMaxs)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startChunks := time.Now()
	maxChunksVal := maxChunks(data)
	elapsedChunks := time.Since(startChunks).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxChunksVal, elapsedChunks)
}
