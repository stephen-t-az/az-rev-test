package cart

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestSubtotalMultiQty(t *testing.T) {
	c := New()
	c.Add("apple", 3, 0.50)
	c.Add("pear", 2, 0.80)
	got := c.Subtotal()
	want := 3.10
	if !almostEqual(got, want) {
		t.Errorf("Subtotal() = %v, want %v", got, want)
	}
}

func TestSubtotalSingleUnit(t *testing.T) {
	c := New()
	c.Add("x", 1, 1.0)
	got := c.Subtotal()
	want := 1.0
	if !almostEqual(got, want) {
		t.Errorf("Subtotal() = %v, want %v", got, want)
	}
}

func TestApplyDiscount20Pct(t *testing.T) {
	got := ApplyDiscount(100.0, 20)
	want := 80.0
	if !almostEqual(got, want) {
		t.Errorf("ApplyDiscount(100.0, 20) = %v, want %v", got, want)
	}
}

func TestApplyDiscountZero(t *testing.T) {
	got := ApplyDiscount(50.0, 0)
	want := 50.0
	if !almostEqual(got, want) {
		t.Errorf("ApplyDiscount(50.0, 0) = %v, want %v", got, want)
	}
}

func TestApplyDiscountFull(t *testing.T) {
	got := ApplyDiscount(50.0, 100)
	want := 0.0
	if !almostEqual(got, want) {
		t.Errorf("ApplyDiscount(50.0, 100) = %v, want %v", got, want)
	}
}

func TestApplyDiscount50Pct(t *testing.T) {
	got := ApplyDiscount(200.0, 50)
	want := 100.0
	if !almostEqual(got, want) {
		t.Errorf("ApplyDiscount(200.0, 50) = %v, want %v", got, want)
	}
}