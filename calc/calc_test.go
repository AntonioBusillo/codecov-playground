package calc

import (
	"errors"
	"testing"
)

func TestAddSubMul(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add = %d, want 5", got)
	}
	if got := Sub(7, 3); got != 4 {
		t.Fatalf("Sub = %d, want 4", got)
	}
	if got := Mul(4, 5); got != 20 {
		t.Fatalf("Mul = %d, want 20", got)
	}
}

func TestDiv(t *testing.T) {
	got, err := Div(9, 3)
	if err != nil || got != 3 {
		t.Fatalf("Div = (%d, %v), want (3, nil)", got, err)
	}
	if _, err := Div(1, 0); !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("Div by zero error = %v, want ErrDivideByZero", err)
	}
}

func TestMod(t *testing.T) {
	got, err := Mod(10, 4)
	if err != nil || got != 2 {
		t.Fatalf("Mod = (%d, %v), want (2, nil)", got, err)
	}
	if _, err := Mod(1, 0); !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("Mod by zero error = %v, want ErrDivideByZero", err)
	}
}

func TestClampInsideAndOutside(t *testing.T) {
	cases := []struct {
		v, min, max, want int
	}{
		{5, 1, 10, 5},
		{-5, 1, 10, 1},
		{50, 1, 10, 10},
	}
	for _, c := range cases {
		if got := Clamp(c.v, c.min, c.max); got != c.want {
			t.Fatalf("Clamp(%d,%d,%d) = %d, want %d", c.v, c.min, c.max, got, c.want)
		}
	}
}

func TestAbs(t *testing.T) {
	if got := Abs(-7); got != 7 {
		t.Fatalf("Abs(-7) = %d, want 7", got)
	}
	if got := Abs(7); got != 7 {
		t.Fatalf("Abs(7) = %d, want 7", got)
	}
}

func TestSignNegativeAndZero(t *testing.T) {
	if got := Sign(-5); got != -1 {
		t.Fatalf("Sign(-5) = %d, want -1", got)
	}
	if got := Sign(0); got != 0 {
		t.Fatalf("Sign(0) = %d, want 0", got)
	}
}

func TestIsPrime(t *testing.T) {
	cases := map[int]bool{
		0:  false,
		1:  false,
		2:  true,
		3:  true,
		4:  false,
		9:  false,
		17: true,
		25: false,
	}
	for n, want := range cases {
		if got := IsPrime(n); got != want {
			t.Fatalf("IsPrime(%d) = %v, want %v", n, got, want)
		}
	}
}
