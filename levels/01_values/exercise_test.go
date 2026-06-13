package level01

import "testing"

func TestBasicValues(t *testing.T) {
	n, word, ok := BasicValues()
	if n != 0 || word != "go" || !ok {
		t.Fatalf("BasicValues() = (%d, %q, %v), want (0, %q, true)", n, word, ok, "go")
	}
}
