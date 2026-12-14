//go:build integration

package integration_test

import (
	"testing"

	"github.com/AntonioBusillo/codecov-playground/calc"
	"github.com/AntonioBusillo/codecov-playground/internal/store"
	"github.com/AntonioBusillo/codecov-playground/textutil"
)

func TestCalcStoreTextIntegration(t *testing.T) {
	if got := calc.Add(20, 22); got != 42 {
		t.Fatalf("Add = %d, want 42", got)
	}
	if got := textutil.Normalize("  Integration   TEST  "); got != "integration test" {
		t.Fatalf("Normalize = %q", got)
	}

	s := store.New()
	if err := s.Set("answer", "42"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if v, ok := s.Get("answer"); !ok || v != "42" {
		t.Fatalf("Get(answer) = (%q,%v), want (42,true)", v, ok)
	}
}
