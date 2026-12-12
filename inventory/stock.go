package inventory

// Restock adds qty units of an existing SKU and returns the new quantity.
func (s *Store) Restock(sku string, qty int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	it := s.items[sku]
	it.Qty += qty
	s.items[sku] = it
	return it.Qty
}

// Remove deletes a SKU from the store.
func (s *Store) Remove(sku string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, sku)
}
