package main

import (
	"fmt"
	"os"
	"strconv"

	"az-rev-test/cart"
)

func main() {
	c := cart.New()
	c.Add("apple", 3, 0.5)
	c.Add("pear", 2, 0.8)

	percent, _ := strconv.Atoi(os.Getenv("DISCOUNT"))
	fmt.Printf("subtotal %.2f, to pay %.2f\n", c.Subtotal(), cart.ApplyDiscount(c.Subtotal(), percent))
}
