package mathutils

import (
	"fmt"
	"testing"
)

// --- Functions we want to test ---

func IntMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func IntMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// --- Unit Tests ---

func TestIntMin(t *testing.T) {
	got := IntMin(2, -2)
	want := -2
	if got != want {
		t.Errorf("IntMin(2, -2) = %d; want %d", got, want)
	}
}

func TestIntMax(t *testing.T) {
	got := IntMax(2, -2)
	want := 2
	if got != want {
		t.Errorf("IntMax(2, -2) = %d; want %d", got, want)
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{[]int{-1, -2, -3}, -6},
		{[]int{5}, 5},
		{[]int{}, 0},
	}

	for _, tt := range tests {
		name := fmt.Sprintf("%v", tt.nums)
		t.Run(name, func(t *testing.T) {
			got := Sum(tt.nums)
			if got != tt.want {
				t.Errorf("Sum(%v) = %d; want %d", tt.nums, got, tt.want)
			}
		})
	}
}

// --- Benchmark Example ---

func BenchmarkSum(b *testing.B) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		_ = Sum(nums)
	}
}
