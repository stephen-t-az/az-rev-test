package main

import (
	"fmt"
	"os"
	"sort"

	"az-rev-test/inventory"
)

func main() {
	s := inventory.New()
	appleQty, err := inventory.ParseQty("3")
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid qty:", err)
		os.Exit(1)
	}
	pearQty, err := inventory.ParseQty("12")
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid qty:", err)
		os.Exit(1)
	}
	s.Put(inventory.Item{SKU: "apple", Qty: appleQty, Price: 0.5})
	s.Put(inventory.Item{SKU: "pear", Qty: pearQty, Price: 0.8})

	low := s.LowStock(5)
	sort.Strings(low)
	fmt.Println("items:", s.Count(), "avg price:", s.AveragePrice())
	fmt.Println("low stock:", inventory.Page(low, 0, 10))
	if len(os.Args) > 1 {
		qty, err := inventory.ParseQty(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid qty:", err)
			os.Exit(1)
		}
		fmt.Println("parsed qty:", qty)
	}
}
