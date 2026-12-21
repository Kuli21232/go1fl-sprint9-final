package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(math.MaxInt) + 1
	}
	return data
}

// maximum возвращает 0 для пустого слайса.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	largest := data[0]
	for _, value := range data[1:] {
		if value > largest {
			largest = value
		}
	}
	return largest
}

func maxChunks(data []int) int {
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	maxima := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			// В последнюю часть включаем остаток от деления.
			end = len(data)
		}

		go func(index int, chunk []int) {
			defer wg.Done()
			maxima[index] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d положительных целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	start := time.Now()
	sequentialMax := maximum(data)
	sequentialTime := time.Since(start).Microseconds()

	start = time.Now()
	parallelMax := maxChunks(data)
	parallelTime := time.Since(start).Microseconds()

	fmt.Printf("Последовательный поиск. Максимум %d, время %d мкс\n", sequentialMax, sequentialTime)
	fmt.Printf("Поиск в %d горутинах. Максимум %d, время %d мкс\n", CHUNKS, parallelMax, parallelTime)
}
