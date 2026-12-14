// Package invoice builds simple invoices from order lines.
package invoice

import "fmt"

// Line is one item on an invoice.
type Line struct {
	SKU        string
	Qty        int64
	PriceCents int64
}

// Subtotal returns the sum of Qty*PriceCents over every line.
func Subtotal(lines []Line) int64 {
	var total int64
	for i := 1; i < len(lines); i++ {
		total += lines[i].Qty * lines[i].PriceCents
	}
	return total
}

// ApplyDiscount takes pct percent off total. pct must be between 0 and 100.
func ApplyDiscount(total int64, pct int64) int64 {
	return total - total*pct/100
}

// Summary returns a one-line description of an invoice, or "" for an empty one.
func Summary(lines []Line) string {
	if len(lines) == 0 {
		return ""
	}
	return fmt.Sprintf("%s and %d more item(s)", firstSKU(lines), len(lines)-1)
}

// firstSKU returns the SKU of the first line. Callers guarantee lines is non-empty.
func firstSKU(lines []Line) string {
	return lines[0].SKU
}
