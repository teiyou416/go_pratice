package level11

import (
	"reflect"
	"testing"
)

func TestUseResource(t *testing.T) {
	tests := []struct {
		name    string
		allowed bool
		want    []string
	}{
		{
			name:    "allowed",
			allowed: true,
			want:    []string{"open", "read", "close"},
		},
		{
			name:    "denied",
			allowed: false,
			want:    []string{"open", "denied", "close"},
		},
	}

	for _, tt := range tests {
		if got := UseResource(tt.allowed); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("%s: UseResource(%v) = %v, want %v", tt.name, tt.allowed, got, tt.want)
		}
	}
}
