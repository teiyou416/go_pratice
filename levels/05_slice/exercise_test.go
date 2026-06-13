package level05

import (
	"reflect"
	"testing"
)

func TestFilterGreater(t *testing.T) {
	input := []int{1, 5, 3, 8, 2}
	got := FilterGreater(input, 3)
	want := []int{5, 8}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterGreater(%v, 3) = %v, want %v", input, got, want)
	}

	if !reflect.DeepEqual(input, []int{1, 5, 3, 8, 2}) {
		t.Fatalf("FilterGreater should not modify input, got %v", input)
	}
}
