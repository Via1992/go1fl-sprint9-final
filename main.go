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

var (
	wg sync.WaitGroup
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	slice := make([]int, 0, size)
	src := rand.NewSource(time.Now().Unix())
	random := rand.New(src)

	if size == 0 {
		return []int{}
	}

	for i := 0; i < size; i++ {
		slice = append(slice, random.Int())
	}

	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var max int

	for i := 0; i < len(data); i++ {
		if max < data[i] {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) < 8 {
		return 0
	}

	sizeSlice := len(data) / CHUNKS

	result := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * sizeSlice

		end := start + sizeSlice

		if i == CHUNKS-1 {
			end = len(data)
		}

		part := data[start:end]

		wg.Add(1)
		go func(ink int, part []int) {
			defer wg.Done()

			maxi := maximum(part)

			result[ink] = maxi

		}(i, part)

	}

	wg.Wait()

	maxRes := maximum(result)

	return maxRes
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	randomSlice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(randomSlice)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(randomSlice)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
