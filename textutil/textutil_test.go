package textutil

import "testing"

func TestNormalize(t *testing.T) {
	if got := Normalize("  Hello   WORLD  "); got != "hello world" {
		t.Fatalf("Normalize = %q, want %q", got, "hello world")
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("abcdef", 3); got != "abc" {
		t.Fatalf("Truncate = %q, want %q", got, "abc")
	}
	if got := Truncate("abc", 10); got != "abc" {
		t.Fatalf("Truncate short = %q, want %q", got, "abc")
	}
	if got := Truncate("abc", 0); got != "" {
		t.Fatalf("Truncate zero = %q, want empty", got)
	}
}

func TestTitle(t *testing.T) {
	if got := Title("hello"); got != "Hello" {
		t.Fatalf("Title = %q, want %q", got, "Hello")
	}
	if got := Title(""); got != "" {
		t.Fatalf("Title empty = %q, want empty", got)
	}
}
