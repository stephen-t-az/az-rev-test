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
	fmt.Println("low stock:", inventory.Page(low, 0, 10))

	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <sku> <qty>")
		os.Exit(1)
	}
	qty, err := inventory.ParseQty(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid quantity:", err)
		os.Exit(1)
	}
	if qty <= 0 {
		fmt.Fprintln(os.Stderr, "quantity must be positive")
		os.Exit(1)
	}
	left, err := s.Reserve(os.Args[1], qty)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reserve failed:", err)
		os.Exit(1)
	}
	fmt.Println("reserved", qty, "of", os.Args[1], "- left:", left)
}
