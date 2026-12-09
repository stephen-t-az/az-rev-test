package main

import (
	"fmt"
	"os"
	"sort"

	"az-rev-test/inventory"
)

func main() {
	s := inventory.New()
	s.Put(inventory.Item{SKU: "apple", Qty: inventory.ParseQty("3"), Price: 0.5})
	s.Put(inventory.Item{SKU: "pear", Qty: inventory.ParseQty("12"), Price: 0.8})

	low := s.LowStock(5)
	sort.Strings(low)
	fmt.Println("items:", s.Count(), "avg price:", s.AveragePrice())
	fmt.Println("low stock:", inventory.Page(low, 0, 10))
	if len(os.Args) > 1 {
		fmt.Println("parsed qty:", inventory.ParseQty(os.Args[1]))
	}
}
