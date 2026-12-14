package invoice

import (
	"fmt"
	"strings"
)

// Render formats lines as a plain-text table, one line per item.
func Render(lines []Line) string {
	var b strings.Builder
	b.WriteString("SKU        QTY      PRICE\n")
	for _, l := range lines {
		fmt.Fprintf(&b, "%-10s %3d %10.2f\n", l.SKU, l.Qty, float64(l.PriceCents)/100)
	}
	return b.String()
}
