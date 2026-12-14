// Package shipping prices parcels by destination zone and weight.
package shipping

import (
	"fmt"
	"strings"
)

// zoneBaseCents is the flat charge per destination zone.
var zoneBaseCents = map[string]int64{"Z1": 500, "Z2": 800, "Z3": 1200}

// perKgCents is charged for every started kilogram.
const perKgCents = 100

// Zone returns the zone prefix of a postal code such as "Z3-12345".
func Zone(code string) string {
	return strings.SplitN(code, "-", 2)[0]
}

// RateCents returns the shipping price in cents for a parcel of grams going to
// zone. It charges perKgCents for every started kilogram (ceiling division).
// Returns an error when zone is not recognised.
func RateCents(zone string, grams int) (int64, error) {
	base, ok := zoneBaseCents[zone]
	if !ok {
		return 0, fmt.Errorf("shipping: unknown zone %q", zone)
	}
	return base + perKgCents*int64((grams+999)/1000), nil
}
