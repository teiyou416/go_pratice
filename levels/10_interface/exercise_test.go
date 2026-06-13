package level10

import "testing"

func TestGreeter(t *testing.T) {
	if got := (Person{Name: "Ada"}).Greet(); got != "hello, Ada" {
		t.Fatalf("Person{Name: %q}.Greet() = %q, want %q", "Ada", got, "hello, Ada")
	}
	if got := (Person{}).Greet(); got != "hello, anonymous" {
		t.Fatalf("Person{}.Greet() = %q, want %q", got, "hello, anonymous")
	}
	if got := Welcome(Person{Name: "Go"}); got != "hello, Go!" {
		t.Fatalf("Welcome(Person{Name: %q}) = %q, want %q", "Go", got, "hello, Go!")
	}
}
