package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{
			name:     "size 0",
			size:     0,
			expected: 0,
		},
		{
			name:     "size 1",
			size:     1,
			expected: 1,
		},
		{
			name:     "size 10",
			size:     10,
			expected: 10,
		},
		{
			name:     "size 100",
			size:     100,
			expected: 100,
		},
		{
			name:     "negative size",
			size:     -5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) = length %d, expected %d", tt.size, len(result), tt.expected)
			}

			// Проверяем, что все числа неотрицательные
			for i, num := range result {
				if num < 0 {
					t.Errorf("Expected non-negative number, got %d at position %d", num, i)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "multiple elements",
			data:     []int{1, 5, 3, 9, 2},
			expected: 9,
		},
		{
			name:     "all equal",
			data:     []int{7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "max at beginning",
			data:     []int{100, 50, 25, 10},
			expected: 100,
		},
		{
			name:     "max at end",
			data:     []int{10, 20, 30, 40},
			expected: 40,
		},
		{
			name:     "negative numbers",
			data:     []int{-10, -5, -20, -1},
			expected: -1,
		},
		{
			name:     "mixed positive negative",
			data:     []int{-10, 0, 5, -3, 10},
			expected: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "multiple elements less than chunks",
			data:     []int{1, 2, 3, 4},
			expected: 4,
		},
		{
			name:     "exactly CHUNKS elements",
			data:     []int{10, 20, 30, 40, 50, 60, 70, 80},
			expected: 80,
		},
		{
			name:     "multiple chunks with max",
			data:     []int{1, 2, 3, 100, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			expected: 100,
		},
		{
			name:     "negative numbers with chunks",
			data:     []int{-10, -5, -20, -1, -3, -8, -15, -2, -7, -4},
			expected: -1,
		},
		{
			name:     "max in first chunk",
			data:     []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			expected: 100,
		},
		{
			name:     "max in last chunk",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 100},
			expected: 100,
		},
		{
			name:     "large slice",
			data:     make([]int, 1000),
			expected: 999,
		},
		{
			name:     "all zeros",
			data:     make([]int, 100),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Для теста с большим слайсом
			if tt.name == "large slice" {
				for i := 0; i < len(tt.data)-1; i++ {
					tt.data[i] = i
				}
				tt.data[len(tt.data)-1] = 999
			}

			// Для теста "all zeros" слайс уже инициализирован нулями
			if tt.name == "all zeros" {
				// Ничего не делаем, слайс уже заполнен нулями
			}

			result := maxChunks(tt.data)
			if result != tt.expected {
				// Показываем только первые 10 элементов для читаемости
				sliceToShow := tt.data
				if len(tt.data) > 10 {
					sliceToShow = tt.data[:10]
				}
				t.Errorf("maxChunks(%v...) = %d, expected %d", sliceToShow, result, tt.expected)
			}
		})
	}
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}

// Вспомогательная функция для тестов
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
