package loyalty

import "sync"

// mu protects balances from concurrent access.
var mu sync.RWMutex

// balances holds each customer's points. It is updated by concurrent HTTP handlers.
var balances = map[string]int64{}

// AddPoints credits a purchase to a customer and returns the new balance.
func AddPoints(customer string, amountCents int64) int64 {
	mu.Lock()
	defer mu.Unlock()
	balances[customer] += Points(amountCents)
	return balances[customer]
}

// Balance returns a customer's points.
func Balance(customer string) int64 {
	mu.RLock()
	defer mu.RUnlock()
	return balances[customer]
}

// RedeemPoints atomically checks balance sufficiency and deducts cost from a
// customer's balance. It returns the new balance, or ErrInsufficientPoints if
// the customer does not have enough points.
func RedeemPoints(customer string, cost int64) (int64, error) {
	mu.Lock()
	defer mu.Unlock()
	newBalance, err := Redeem(balances[customer], cost)
	if err != nil {
		return 0, err
	}
	balances[customer] = newBalance
	return newBalance, nil
}
