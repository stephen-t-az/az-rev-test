// Package inventory tracks stock levels for a small shop.
package inventory

import (
	"errors"
	"strconv"
	"sync"
)

// ErrNotFound is returned when an operation targets a SKU that does not exist in the store.
var ErrNotFound = errors.New("inventory: SKU not found")

// Item is one product line.
type Item struct {
	SKU   string
	Qty   int
	Price float64
}

// Store holds items by SKU and is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	items map[string]Item
}

// New returns an empty store.
func New() *Store {
	return &Store{items: map[string]Item{}}
}

// Put adds or replaces an item.
func (s *Store) Put(it Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[it.SKU] = it
}

// Count returns the number of distinct items.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// AveragePrice returns the mean price across all items.
func (s *Store) AveragePrice() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.items) == 0 {
		return 0
	}
	total := 0.0
	for _, it := range s.items {
		total += it.Price
	}
	return total / float64(len(s.items))
}

// LowStock returns the SKUs whose quantity is below threshold.
func (s *Store) LowStock(threshold int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []string
	for sku, it := range s.items {
		if it.Qty <= threshold {
			out = append(out, sku)
		}
	}
	return out
}

// Page returns up to size SKUs starting at offset from a sorted list.
func Page(skus []string, offset, size int) []string {
	if offset < 0 || offset >= len(skus) {
		return []string{}
	}
	end := offset + size
	if end > len(skus) {
		end = len(skus)
	}
	return skus[offset:end]
}

// ParseQty parses a quantity typed by a user. Returns the parsed quantity and any parse error.
func ParseQty(raw string) (int, error) {
	return strconv.Atoi(raw)
}
