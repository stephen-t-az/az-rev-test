package main

import (
	"fmt"

	"az-rev-test/billing"
)

func main() {
	var inv billing.Invoice
	inv.Add(billing.Line{SKU: "apple", Qty: 3, UnitCents: 50})
	inv.Add(billing.Line{SKU: "pear", Qty: 2, UnitCents: 80})
	if err := inv.SetDiscount(10); err != nil {
		panic(err)
	}
	fmt.Println("subtotal:", billing.FormatCents(inv.Subtotal()))
	fmt.Println("total:", billing.FormatCents(inv.Total()))
}
