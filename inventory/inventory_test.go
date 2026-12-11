package inventory

import (
	"sync"
	"testing"
)

// ---------------------------------------------------------------------------
// Put & Count
// ---------------------------------------------------------------------------

func TestPutAndCount(t *testing.T) {
	s := New()
	if s.Count() != 0 {
		t.Fatalf("expected 0, got %d", s.Count())
	}
	s.Put(Item{SKU: "a", Qty: 5, Price: 1.0})
	if s.Count() != 1 {
		t.Fatalf("expected 1, got %d", s.Count())
	}
	// Replace same SKU – count should stay 1.
	s.Put(Item{SKU: "a", Qty: 10, Price: 2.0})
	if s.Count() != 1 {
		t.Fatalf("expected 1 after replace, got %d", s.Count())
	}
	s.Put(Item{SKU: "b", Qty: 3, Price: 0.5})
	if s.Count() != 2 {
		t.Fatalf("expected 2, got %d", s.Count())
	}
}

// ---------------------------------------------------------------------------
// AveragePrice
// ---------------------------------------------------------------------------

func TestAveragePriceEmpty(t *testing.T) {
	s := New()
	if s.AveragePrice() != 0 {
		t.Fatalf("expected 0 for empty store")
	}
}

func TestAveragePriceSingle(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "x", Qty: 1, Price: 3.0})
	if s.AveragePrice() != 3.0 {
		t.Fatalf("expected 3.0, got %f", s.AveragePrice())
	}
}

func TestAveragePriceMultiple(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "a", Qty: 1, Price: 2.0})
	s.Put(Item{SKU: "b", Qty: 1, Price: 4.0})
	got := s.AveragePrice()
	if got != 3.0 {
		t.Fatalf("expected 3.0, got %f", got)
	}
}

// ---------------------------------------------------------------------------
// LowStock
// ---------------------------------------------------------------------------

func TestLowStockNone(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "a", Qty: 10, Price: 1.0})
	if len(s.LowStock(5)) != 0 {
		t.Fatal("expected no low-stock items")
	}
}

func TestLowStockSome(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "a", Qty: 2, Price: 1.0})
	s.Put(Item{SKU: "b", Qty: 10, Price: 1.0})
	low := s.LowStock(5)
	if len(low) != 1 || low[0] != "a" {
		t.Fatalf("expected [a], got %v", low)
	}
}

func TestLowStockThresholdBoundary(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "a", Qty: 5, Price: 1.0})
	// Qty == threshold → NOT low stock (strict less-than).
	if len(s.LowStock(5)) != 0 {
		t.Fatal("qty equal to threshold should not be low stock")
	}
	if len(s.LowStock(6)) != 1 {
		t.Fatal("qty below threshold should be low stock")
	}
}

// ---------------------------------------------------------------------------
// Reserve – happy path
// ---------------------------------------------------------------------------

func TestReserveSuccess(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 10, Price: 0.5})
	left, err := s.Reserve("apple", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if left != 7 {
		t.Fatalf("expected 7 left, got %d", left)
	}
}

func TestReserveExactStock(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "pear", Qty: 5, Price: 0.8})
	left, err := s.Reserve("pear", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if left != 0 {
		t.Fatalf("expected 0 left, got %d", left)
	}
}

// ---------------------------------------------------------------------------
// Reserve – SKU not found
// ---------------------------------------------------------------------------

func TestReserveSKUNotFound(t *testing.T) {
	s := New()
	_, err := s.Reserve("ghost", 1)
	if err == nil {
		t.Fatal("expected error for missing SKU, got nil")
	}
}

// ---------------------------------------------------------------------------
// Reserve – insufficient stock
// ---------------------------------------------------------------------------

func TestReserveInsufficientStock(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 2, Price: 0.5})
	_, err := s.Reserve("apple", 5)
	if err == nil {
		t.Fatal("expected error for insufficient stock, got nil")
	}
}

// ---------------------------------------------------------------------------
// Reserve – zero or negative quantity
// ---------------------------------------------------------------------------

func TestReserveZeroQty(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 10, Price: 0.5})
	_, err := s.Reserve("apple", 0)
	if err == nil {
		t.Fatal("expected error for zero quantity, got nil")
	}
}

func TestReserveNegativeQty(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 10, Price: 0.5})
	_, err := s.Reserve("apple", -3)
	if err == nil {
		t.Fatal("expected error for negative quantity, got nil")
	}
}

// ---------------------------------------------------------------------------
// Reserve – concurrency safety
// ---------------------------------------------------------------------------

func TestReserveConcurrency(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "widget", Qty: 1000, Price: 1.0})

	const goroutines = 50
	const perGoroutine = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			_, _ = s.Reserve("widget", perGoroutine)
		}()
	}
	wg.Wait()

	// All reservations should have succeeded (50*10 = 500 ≤ 1000).
	// Verify remaining stock is exactly 500.
	left, err := s.Reserve("widget", 0)
	// qty=0 returns error but we can check via LowStock or a direct Reserve of 1.
	_ = left
	_ = err

	// Reserve 1 more to read the remaining qty.
	remaining, err := s.Reserve("widget", 1)
	if err != nil {
		t.Fatalf("final reserve failed: %v", err)
	}
	// 1000 - 500 - 1 = 499
	if remaining != 499 {
		t.Fatalf("expected 499 remaining after concurrent reserves, got %d", remaining)
	}
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

func TestPageExact(t *testing.T) {
	skus := []string{"a", "b", "c", "d", "e"}
	got := Page(skus, 0, 3)
	if len(got) != 3 {
		t.Fatalf("expected 3 items, got %d: %v", len(got), got)
	}
}

func TestPageOffsetMid(t *testing.T) {
	skus := []string{"a", "b", "c", "d", "e"}
	got := Page(skus, 2, 2)
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d: %v", len(got), got)
	}
	if got[0] != "c" || got[1] != "d" {
		t.Fatalf("expected [c d], got %v", got)
	}
}

func TestPageClampedAtEnd(t *testing.T) {
	skus := []string{"a", "b", "c"}
	// Requesting 10 from offset 1 should return only 2 items (b, c).
	got := Page(skus, 1, 10)
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d: %v", len(got), got)
	}
}

func TestPageOffsetOutOfRange(t *testing.T) {
	skus := []string{"a", "b"}
	if Page(skus, 5, 3) != nil {
		t.Fatal("expected nil for out-of-range offset")
	}
}

func TestPageNegativeOffset(t *testing.T) {
	skus := []string{"a", "b"}
	if Page(skus, -1, 3) != nil {
		t.Fatal("expected nil for negative offset")
	}
}

func TestPageSizeOne(t *testing.T) {
	skus := []string{"a", "b", "c"}
	got := Page(skus, 0, 1)
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("expected [a], got %v", got)
	}
}

// ---------------------------------------------------------------------------
// ParseQty
// ---------------------------------------------------------------------------

func TestParseQtyValid(t *testing.T) {
	qty, err := ParseQty("42")
	if err != nil || qty != 42 {
		t.Fatalf("expected 42, nil; got %d, %v", qty, err)
	}
}

func TestParseQtyInvalid(t *testing.T) {
	_, err := ParseQty("abc")
	if err == nil {
		t.Fatal("expected error for non-numeric input")
	}
}

func TestParseQtyEmpty(t *testing.T) {
	_, err := ParseQty("")
	if err == nil {
		t.Fatal("expected error for empty string")
	}
}

func TestParseQtyNegative(t *testing.T) {
	qty, err := ParseQty("-5")
	if err != nil || qty != -5 {
		t.Fatalf("expected -5, nil; got %d, %v", qty, err)
	}
}