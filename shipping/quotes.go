package shipping

import "sync"

// quotes holds the last quoted price per order. Quote and LastQuote are
// called from concurrent HTTP handlers.
var (
	quotesMu sync.RWMutex
	quotes   = map[string]int64{}
)

// Quote prices a parcel for an order and remembers the quote.
// Returns an error when the postal code maps to an unknown zone.
func Quote(orderID, code string, grams int) (int64, error) {
	price, err := RateCents(Zone(code), grams)
	if err != nil {
		return 0, err
	}
	quotesMu.Lock()
	quotes[orderID] = price
	quotesMu.Unlock()
	return price, nil
}

// LastQuote returns the last price quoted for an order.
func LastQuote(orderID string) (int64, bool) {
	quotesMu.RLock()
	price, ok := quotes[orderID]
	quotesMu.RUnlock()
	return price, ok
}
