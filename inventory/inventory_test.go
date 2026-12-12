package inventory

import (
	"testing"
)

func TestStore_Put_and_Count(t *testing.T) {
	s := New()
	if s.Count() != 0 {
		t.Fatalf("expected 0 items, got %d", s.Count())
	}
	s.Put(Item{SKU: "apple", Qty: 5, Price: 1.0})
	if s.Count() != 1 {
		t.Fatalf("expected 1 item, got %d", s.Count())
	}
	// Replacing same SKU should not increase count
	s.Put(Item{SKU: "apple", Qty: 10, Price: 1.5})
	if s.Count() != 1 {
		t.Fatalf("expected 1 item after replace, got %d", s.Count())
	}
	s.Put(Item{SKU: "pear", Qty: 3, Price: 0.8})
	if s.Count() != 2 {
		t.Fatalf("expected 2 items, got %d", s.Count())
	}
}

func TestStore_AveragePrice_empty(t *testing.T) {
	s := New()
	if got := s.AveragePrice(); got != 0 {
		t.Fatalf("expected 0 for empty store, got %f", got)
	}
}

func TestStore_AveragePrice_nonEmpty(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "a", Qty: 1, Price: 2.0})
	s.Put(Item{SKU: "b", Qty: 1, Price: 4.0})
	want := 3.0
	if got := s.AveragePrice(); got != want {
		t.Fatalf("expected average %f, got %f", want, got)
	}
}

func TestStore_LowStock_boundary(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 5, Price: 1.0})
	s.Put(Item{SKU: "pear", Qty: 10, Price: 0.8})
	s.Put(Item{SKU: "mango", Qty: 3, Price: 2.0})

	// threshold == Qty should include that item (<=)
	low := s.LowStock(5)
	found := map[string]bool{}
	for _, sku := range low {
		found[sku] = true
	}
	if !found["apple"] {
		t.Error("expected apple (qty==threshold) to be in low stock")
	}
	if !found["mango"] {
		t.Error("expected mango (qty<threshold) to be in low stock")
	}
	if found["pear"] {
		t.Error("did not expect pear (qty>threshold) to be in low stock")
	}
}

func TestPage_offset0(t *testing.T) {
	skus := []string{"a", "b", "c", "d"}
	got := Page(skus, 0, 2)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("unexpected Page result: %v", got)
	}
}

func TestPage_offsetLastElement(t *testing.T) {
	skus := []string{"a", "b", "c"}
	// offset at last element (index 2)
	got := Page(skus, 2, 5)
	if len(got) != 1 || got[0] != "c" {
		t.Fatalf("expected [c], got %v", got)
	}
}

func TestPage_offsetBeyondLen(t *testing.T) {
	skus := []string{"a", "b", "c"}
	got := Page(skus, 10, 2)
	if len(got) != 0 {
		t.Fatalf("expected empty slice for offset >= len, got %v", got)
	}
}

func TestPage_sizeLargerThanRemaining(t *testing.T) {
	skus := []string{"a", "b", "c"}
	got := Page(skus, 1, 100)
	if len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Fatalf("expected [b c], got %v", got)
	}
}

func TestPage_negativeOffset(t *testing.T) {
	skus := []string{"a", "b", "c"}
	got := Page(skus, -1, 2)
	if len(got) != 0 {
		t.Fatalf("expected empty slice for negative offset, got %v", got)
	}
}

func TestParseQty_valid(t *testing.T) {
	qty, err := ParseQty("42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if qty != 42 {
		t.Fatalf("expected 42, got %d", qty)
	}
}

func TestParseQty_invalid(t *testing.T) {
	_, err := ParseQty("not-a-number")
	if err == nil {
		t.Fatal("expected error for invalid qty, got nil")
	}
}