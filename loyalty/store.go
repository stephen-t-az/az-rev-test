package loyalty

// balances holds each customer's points. It is updated by concurrent HTTP handlers.
var balances = map[string]int64{}

// AddPoints credits a purchase to a customer and returns the new balance.
func AddPoints(customer string, amountCents int64) int64 {
	balances[customer] += Points(amountCents)
	return balances[customer]
}

// Balance returns a customer's points.
func Balance(customer string) int64 {
	return balances[customer]
}
