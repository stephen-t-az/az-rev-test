package cart

import "sync"

// Line is one product in a cart.
type Line struct {
	SKU   string
	Qty   int
	Price float64 // unit price
}

// Cart holds lines keyed by SKU. It is safe for concurrent use.
type Cart struct {
	mu    sync.Mutex
	lines map[string]Line
}

// New returns an empty cart.
func New() *Cart {
	return &Cart{lines: map[string]Line{}}
}

// Add puts qty units of a SKU in the cart at the given unit price.
func (c *Cart) Add(sku string, qty int, price float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.lines[sku]
	l.SKU, l.Price = sku, price
	l.Qty += qty
	c.lines[sku] = l
}

// Subtotal is the sum of qty * unit price over all lines.
func (c *Cart) Subtotal() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	total := 0.0
	for _, l := range c.lines {
		total += l.Price * float64(l.Qty)
	}
	return total
}
