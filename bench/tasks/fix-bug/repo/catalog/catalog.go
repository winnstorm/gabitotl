// Package catalog holds the products of the shop. Prices are in cents.
package catalog

import "fmt"

// Product is something the shop sells.
type Product struct {
	SKU, Name string
	Cents     int
}

var products = []Product{
	{"NB-1", "Notebook", 333},
	{"PN-1", "Pen", 125},
	{"BG-1", "Bag", 4599},
	{"ST-1", "Stickers", 5},
}

// Find returns the product with the given SKU.
func Find(sku string) (Product, error) {
	for _, p := range products {
		if p.SKU == sku {
			return p, nil
		}
	}
	return Product{}, fmt.Errorf("catalog: unknown product %q", sku)
}
