package billing

// applyPercent returns pct percent of cents.
func applyPercent(cents int64, pct int) int64 {
	return cents * int64(pct) / 100
}
