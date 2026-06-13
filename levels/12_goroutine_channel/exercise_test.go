package level12

import "testing"

func TestSumSquares(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1, 2, 3}, 14},
		{[]int{-2, 4}, 20},
	}

	for _, tt := range tests {
		if got := SumSquares(tt.nums); got != tt.want {
			t.Fatalf("SumSquares(%v) = %d, want %d", tt.nums, got, tt.want)
		}
	}
}
