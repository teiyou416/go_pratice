package level02

import "testing"

func TestGrade(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{-1, "invalid"},
		{101, "invalid"},
		{95, "A"},
		{89, "B"},
		{70, "C"},
		{59, "D"},
	}

	for _, tt := range tests {
		if got := Grade(tt.score); got != tt.want {
			t.Fatalf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}
}
