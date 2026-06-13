package level04

import "testing"

func TestSumEven(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{-3, 0},
		{0, 0},
		{1, 0},
		{2, 2},
		{10, 30},
	}

	for _, tt := range tests {
		if got := SumEven(tt.n); got != tt.want {
			t.Fatalf("SumEven(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}
