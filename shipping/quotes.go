package shipping

// quotes holds the last quoted price per order. Quote and LastQuote are
// called from concurrent HTTP handlers.
var quotes = map[string]int64{}

// Quote prices a parcel for an order and remembers the quote.
func Quote(orderID, code string, grams int) int64 {
	price := RateCents(Zone(code), grams)
	quotes[orderID] = price
	return price
}

// LastQuote returns the last price quoted for an order.
func LastQuote(orderID string) (int64, bool) {
	price, ok := quotes[orderID]
	return price, ok
}
