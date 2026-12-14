package store

import (
	"errors"
	"reflect"
	"testing"
)

func TestSetGetDelete(t *testing.T) {
	s := New()
	if err := s.Set("a", "1"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := s.Set("b", "2"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if v, ok := s.Get("a"); !ok || v != "1" {
		t.Fatalf("Get(a) = (%q,%v), want (1,true)", v, ok)
	}
	s.Delete("a")
	if _, ok := s.Get("a"); ok {
		t.Fatal("Get(a) after Delete: still present")
	}
	if s.Len() != 1 {
		t.Fatalf("Len = %d, want 1", s.Len())
	}
	if got := s.Keys(); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("Keys = %v, want [b]", got)
	}
}

func TestSetEmptyKey(t *testing.T) {
	s := New()
	if err := s.Set("", "x"); !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("Set empty key error = %v, want ErrEmptyKey", err)
	}
}
