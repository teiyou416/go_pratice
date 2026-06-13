package level09

import "testing"

func TestCounter(t *testing.T) {
	counter := Counter{Value: 10}

	if got := counter.Inc(); got != 11 {
		t.Fatalf("counter.Inc() = %d, want 11", got)
	}
	if counter.Value != 11 {
		t.Fatalf("counter.Value after Inc() = %d, want 11", counter.Value)
	}

	if got := counter.Add(5); got != 16 {
		t.Fatalf("counter.Add(5) = %d, want 16", got)
	}
	if counter.Value != 16 {
		t.Fatalf("counter.Value after Add(5) = %d, want 16", counter.Value)
	}
}
