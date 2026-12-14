package billing

import (
	"fmt"
	"strings"
)

// FormatCents renders cents as "12.34" (or "-12.34").
// Writes to a strings.Builder never fail, so their errors are deliberately ignored.
func FormatCents(c int64) string {
	var b strings.Builder
	if c < 0 {
		b.WriteByte('-')
		c = -c
	}
	fmt.Fprintf(&b, "%d.%02d", c/100, c%100)
	return b.String()
}
