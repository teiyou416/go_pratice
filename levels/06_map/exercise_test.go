package level06

import (
	"reflect"
	"testing"
)

func TestCountWords(t *testing.T) {
	got := CountWords([]string{"go", "test", "go", "code", "test", "go"})
	want := map[string]int{"go": 3, "test": 2, "code": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CountWords() = %#v, want %#v", got, want)
	}
}
