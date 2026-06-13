package level14

import "testing"

func TestMakeAccumulator(t *testing.T) {
	next := MakeAccumulator(3)
	if next == nil {
		t.Fatal("MakeAccumulator returned nil")
	}

	for _, want := range []int{3, 6, 9} {
		if got := next(); got != want {
			t.Fatalf("next() = %d, want %d", got, want)
		}
	}

	other := MakeAccumulator(10)
	if got := other(); got != 10 {
		t.Fatalf("other() = %d, want 10", got)
	}
	if got := next(); got != 12 {
		t.Fatalf("next() = %d, want 12", got)
	}
}
