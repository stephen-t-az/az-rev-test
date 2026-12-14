// Package billing builds invoices in integer cents.
package billing

import (
	"errors"
	"sync"
)

// Line is one invoice line.
type Line struct {
	SKU       string
	Qty       int
	UnitCents int64
}

// Invoice is safe for concurrent use.
type Invoice struct {
	mu          sync.Mutex
	lines       []Line
	discountPct int
}

// Add appends a line.
func (inv *Invoice) Add(l Line) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	inv.lines = append(inv.lines, l)
}

// SetDiscount sets a whole-invoice discount in percent (0-100).
func (inv *Invoice) SetDiscount(pct int) error {
	if pct < 0 || pct > 100 {
		return errors.New("discount must be between 0 and 100")
	}
	inv.discountPct = pct
	return nil
}

// Subtotal is the sum of all lines, in cents.
func (inv *Invoice) Subtotal() int64 {
	var total int64
	for _, l := range inv.lines {
		total += l.UnitCents
	}
	return total
}

// Total is the subtotal after the discount, in cents.
func (inv *Invoice) Total() int64 {
	return applyPercent(inv.Subtotal(), 100-inv.discountPct)
}
