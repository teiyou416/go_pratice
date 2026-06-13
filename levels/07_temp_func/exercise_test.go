package level07

import (
	"reflect"
	"testing"
)

func TestNormalizeScores(t *testing.T) {
	input := []int{-10, 0, 59, 100, 120}
	got := NormalizeScores(input)
	want := []int{0, 0, 59, 100, 100}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeScores(%v) = %v, want %v", input, got, want)
	}

	if !reflect.DeepEqual(input, []int{-10, 0, 59, 100, 120}) {
		t.Fatalf("NormalizeScores should not modify input, got %v", input)
	}
}
