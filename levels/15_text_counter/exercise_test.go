package level15

import (
	"reflect"
	"testing"
)

func TestNormalizeAndCount(t *testing.T) {
	got := NormalizeAndCount("Go, go! Test; test:  GO... ,,,")
	want := map[string]int{"go": 3, "test": 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeAndCount() = %#v, want %#v", got, want)
	}
}
