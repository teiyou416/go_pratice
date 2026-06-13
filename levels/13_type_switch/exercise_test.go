package level13

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		input any
		want  string
	}{
		{"go", "string:go"},
		{42, "int:42"},
		{true, "bool:true"},
		{nil, "nil"},
		{3.14, "unknown"},
	}

	for _, tt := range tests {
		if got := Describe(tt.input); got != tt.want {
			t.Fatalf("Describe(%#v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
