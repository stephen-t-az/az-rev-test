package inventory

// Restock adds qty units to an existing SKU and returns the new quantity.
// It returns (0, ErrNotFound) when the SKU is not present in the store.
func (s *Store) Restock(sku string, qty int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[sku]
	if !ok {
		return 0, ErrNotFound
	}
	it.Qty += qty
	s.items[sku] = it
	return it.Qty, nil
}

// Remove deletes a SKU from the store.
func (s *Store) Remove(sku string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, sku)
}
