package testgo

import "testing"

func TestHello(t *testing.T) {
	got := Hello()
	want := "hello from test-go"
	if got != want {
		t.Fatalf("Hello() = %q, want %q", got, want)
	}
}
