package main

import (
	"fmt"
	"os"
	"sort"

	"az-rev-test/inventory"
)

func main() {
	s := inventory.New()
	s.Put(inventory.Item{SKU: "apple", Qty: 3, Price: 0.5})
	s.Put(inventory.Item{SKU: "pear", Qty: 12, Price: 0.8})

	low := s.LowStock(5)
	sort.Strings(low)
	fmt.Println("items:", s.Count(), "avg price:", s.AveragePrice())
	fmt.Println("low stock:", low)

	if len(os.Args) > 2 {
		qty, err := inventory.ParseQty(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid qty:", err)
			os.Exit(1)
		}
		newQty, restockErr := s.Restock(os.Args[1], qty)
		if restockErr != nil {
			fmt.Fprintln(os.Stderr, "restock error:", restockErr)
			os.Exit(1)
		}
		fmt.Println(os.Args[1], "now has", newQty)
	}
}
