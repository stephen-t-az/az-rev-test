package inventory

import (
	"sync"
	"testing"
)

func TestStore_Restock(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 3, Price: 1.0})

	newQty, err := s.Restock("apple", 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newQty != 10 {
		t.Fatalf("expected Restock to return 10, got %d", newQty)
	}

	// Restock again to confirm accumulation
	newQty, err = s.Restock("apple", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newQty != 15 {
		t.Fatalf("expected second Restock to return 15, got %d", newQty)
	}
}

func TestStore_Restock_unknownSKU(t *testing.T) {
	s := New()

	qty, err := s.Restock("nonexistent", 5)
	if err == nil {
		t.Fatal("expected ErrNotFound for unknown SKU, got nil error")
	}
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if qty != 0 {
		t.Fatalf("expected returned qty 0 for unknown SKU, got %d", qty)
	}
	// Store must remain empty — no ghost entry should have been inserted.
	if s.Count() != 0 {
		t.Fatalf("expected store to remain empty after Restock of unknown SKU, got count %d", s.Count())
	}
}

func TestStore_Remove(t *testing.T) {
	s := New()
	s.Put(Item{SKU: "apple", Qty: 5, Price: 1.0})
	s.Put(Item{SKU: "pear", Qty: 10, Price: 0.8})

	if s.Count() != 2 {
		t.Fatalf("expected 2 items before remove, got %d", s.Count())
	}

	s.Remove("apple")

	if s.Count() != 1 {
		t.Fatalf("expected 1 item after remove, got %d", s.Count())
	}

	// Removing non-existent SKU should not panic
	s.Remove("nonexistent")
	if s.Count() != 1 {
		t.Fatalf("expected count unchanged after removing nonexistent, got %d", s.Count())
	}
}

func TestStore_Remove_Concurrent(t *testing.T) {
	t.Parallel()

	s := New()
	// Pre-populate with some items
	for i := 0; i < 20; i++ {
		s.Put(Item{SKU: string(rune('a' + i)), Qty: i + 1, Price: float64(i) * 0.5})
	}

	var wg sync.WaitGroup
	// Concurrently run Remove and Put
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sku := string(rune('a' + idx))
			s.Remove(sku)
		}(i)

		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sku := string(rune('A' + idx))
			s.Put(Item{SKU: sku, Qty: idx, Price: float64(idx) * 0.1})
		}(i)
	}

	wg.Wait()
	// Just ensure no panic / data race; count should be valid
	_ = s.Count()
}