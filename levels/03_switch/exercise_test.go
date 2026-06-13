package level03

import "testing"

func TestHTTPStatusText(t *testing.T) {
	tests := map[int]string{
		200: "ok",
		201: "created",
		400: "bad request",
		404: "not found",
		500: "server error",
		302: "unknown",
	}

	for code, want := range tests {
		if got := HTTPStatusText(code); got != want {
			t.Fatalf("HTTPStatusText(%d) = %q, want %q", code, got, want)
		}
	}
}
