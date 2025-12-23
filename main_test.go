package main

import "testing"

// Тесты для функции generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "Generate 100 elements",
			size: 100,
			want: 100,
		},
		{
			name: "Generate 1 element",
			size: 1,
			want: 1,
		},
		{
			name: "Generate 0 elements (empty slice)",
			size: 0,
			want: 0,
		},
		{
			name: "Generate negative size (should return empty slice)",
			size: -10,
			want: 0,
		},
		{
			name: "Generate 1000 elements",
			size: 1000,
			want: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.want {
				t.Errorf("generateRandomElements(%d) returned slice of length %d, want %d", tt.size, len(result), tt.want)
			}

			// Проверяем, что все элементы неотрицательные
			for i, val := range result {
				if val < 0 {
					t.Errorf("generateRandomElements(%d) returned negative value %d at index %d", tt.size, val, i)
				}
			}
		})
	}
}

// Тесты для функции maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Normal slice with positive numbers",
			data: []int{1, 5, 3, 9, 2, 8},
			want: 9,
		},
		{
			name: "Slice with one element",
			data: []int{42},
			want: 42,
		},
		{
			name: "Empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "Slice with all same elements",
			data: []int{5, 5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Maximum at the beginning",
			data: []int{100, 1, 2, 3, 4},
			want: 100,
		},
		{
			name: "Maximum at the end",
			data: []int{1, 2, 3, 4, 100},
			want: 100,
		},
		{
			name: "Slice with zero",
			data: []int{0, 1, 2, 3},
			want: 3,
		},
		{
			name: "Large numbers",
			data: []int{1000000, 999999, 1000001, 500000},
			want: 1000001,
		},
		{
			name: "Two elements",
			data: []int{10, 20},
			want: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, result, tt.want)
			}
		})
	}
}
