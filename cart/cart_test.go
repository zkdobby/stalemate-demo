package cart

import (
	"errors"
	"testing"
)

var basket = []Item{
	{Name: "Mug", Price: 1200, Quantity: 2},
	{Name: "Tea", Price: 600, Quantity: 1},
}

func TestSubtotal(t *testing.T) {
	if got := Subtotal(basket); got != 3000 {
		t.Fatalf("Subtotal = %d, want 3000", got)
	}
}

func TestTotalWithoutCode(t *testing.T) {
	got, err := Total(basket, "")
	if err != nil || got != 3000 {
		t.Fatalf("Total = %d, %v, want 3000, nil", got, err)
	}
}

func TestTotalWithDiscount(t *testing.T) {
	cases := map[string]int{"SAVE10": 2700, "save20": 2400, " SAVE10 ": 2700}
	for code, want := range cases {
		got, err := Total(basket, code)
		if err != nil || got != want {
			t.Errorf("Total(%q) = %d, %v, want %d, nil", code, got, err, want)
		}
	}
}

func TestTotalUnknownCode(t *testing.T) {
	if _, err := Total(basket, "FREE"); !errors.Is(err, ErrUnknownCode) {
		t.Fatalf("Total(FREE) error = %v, want ErrUnknownCode", err)
	}
}
