package level08

import (
	"errors"
	"testing"
)

func TestSafeDivide(t *testing.T) {
	got, err := SafeDivide(9, 3)
	if err != nil || got != 3 {
		t.Fatalf("SafeDivide(9, 3) = (%d, %v), want (3, nil)", got, err)
	}

	got, err = SafeDivide(9, 0)
	if got != 0 || !errors.Is(err, errDivideByZero) {
		t.Fatalf("SafeDivide(9, 0) = (%d, %v), want (0, errDivideByZero)", got, err)
	}
}
