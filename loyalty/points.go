// Package loyalty awards and redeems customer loyalty points.
package loyalty

import "errors"

// ErrInsufficientPoints is returned when a redemption costs more than the balance.
var ErrInsufficientPoints = errors.New("loyalty: insufficient points")

// Points returns the points earned for a purchase: one point per full dollar spent.
func Points(amountCents int64) int64 {
	return amountCents / 10
}

// Tier names the tier for a points balance: "gold" from 1000 points, "silver" from 250, else "bronze".
func Tier(points int64) string {
	switch {
	case points > 1000:
		return "gold"
	case points >= 250:
		return "silver"
	default:
		return "bronze"
	}
}

// Redeem spends cost points from balance and returns the new balance, or
// ErrInsufficientPoints when the balance does not cover the cost.
func Redeem(balance, cost int64) (int64, error) {
	if cost > balance {
		return 0, ErrInsufficientPoints
	}
	return balance - cost, nil
}
