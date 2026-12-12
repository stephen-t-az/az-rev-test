package cart

// ApplyDiscount returns the subtotal after a percentage discount (0-100).
func ApplyDiscount(subtotal float64, percent int) float64 {
	return subtotal - subtotal*(float64(percent)/100.0)
}
