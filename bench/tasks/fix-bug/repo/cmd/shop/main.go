// Command shop prints the total of a purchase: shop [-coupon CODE] SKU...
package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/shop/cart"
)

func main() {
	code := flag.String("coupon", "", "coupon code")
	flag.Parse()
	var c cart.Cart
	for _, sku := range flag.Args() {
		if err := c.Add(sku, 1); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if *code != "" {
		if err := c.Apply(*code); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("%d.%02d\n", c.Total()/100, c.Total()%100)
}
