package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size    int
		wantLen int
	}{
		{-1, 0},
		{0, 0},
		{1, 1},
		{1000, 1000},
	}

	for _, tt := range tests {
		data := generateRandomElements(tt.size)
		if len(data) != tt.wantLen {
			t.Errorf("generateRandomElements(%d) вернула %d элементов, ожидалось %d", tt.size, len(data), tt.wantLen)
		}
		for i, value := range data {
			if value <= 0 {
				t.Fatalf("generateRandomElements(%d)[%d] = %d, ожидалось положительное число", tt.size, i, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"максимум в начале", []int{9, 3, 1}, 9},
		{"максимум в середине", []int{2, 9, 1}, 9},
		{"максимум в конце", []int{1, 2, 9}, 9},
		{"максимум в разных частях", []int{7, 3, 2, 1, 4, 6, 7, 5}, 7},
		{"максимум в остатке", []int{4, 8, 1, 6, 2, 3, 7, 5, 9}, 9},
		{"все равны", []int{4, 4, 4}, 4},
		{"только отрицательные", []int{-5, -2, -8}, -2},
		{"максимум равен нулю", []int{-3, 0, -1}, 0},
		{"границы int", []int{math.MinInt, math.MaxInt}, math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	// Проверяем каждую позицию максимума при разных размерах частей и остатках.
	for size := CHUNKS; size <= 3*CHUNKS; size++ {
		data := make([]int, size)
		for i := range data {
			data[i] = -2
		}

		for i := range data {
			data[i] = -1
			if got := maxChunks(data); got != -1 {
				t.Fatalf("размер %d, максимум на позиции %d: получили %d, ожидалось -1", size, i, got)
			}
			data[i] = -2
		}
	}
}
