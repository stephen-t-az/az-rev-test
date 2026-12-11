package inventory

import "fmt"

// Reserve takes qty units of sku out of stock for an order and returns the remaining quantity.
func (s *Store) Reserve(sku string, qty int) (int, error) {
	if qty <= 0 {
		return 0, fmt.Errorf("reserve %s: quantity must be positive", sku)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[sku]
	if !ok {
		return 0, fmt.Errorf("reserve %s: SKU not found", sku)
	}
	if it.Qty < qty {
		return 0, fmt.Errorf("reserve %s: insufficient stock (have %d, want %d)", sku, it.Qty, qty)
	}
	it.Qty -= qty
	s.items[sku] = it
	return it.Qty, nil
}
