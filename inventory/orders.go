package inventory

import "fmt"

// Reserve takes qty units of sku out of stock for an order and returns the remaining quantity.
func (s *Store) Reserve(sku string, qty int) (int, error) {
	if qty <= 0 {
		return 0, fmt.Errorf("reserve %s: quantity must be positive", sku)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	it := s.items[sku]
	it.Qty -= qty
	s.items[sku] = it
	return it.Qty, nil
}
