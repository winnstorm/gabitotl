// Package cart adds up what a customer buys. Amounts are in cents.
package cart

import (
	"errors"

	"example.com/shop/catalog"
)

type line struct {
	product catalog.Product
	qty     int
}

// Cart is the purchase of one customer.
type Cart struct {
	lines  []line
	coupon Coupon
}

// Add puts qty units of a product in the cart.
func (c *Cart) Add(sku string, qty int) error {
	if qty < 1 {
		return errors.New("cart: the quantity must be positive")
	}
	p, err := catalog.Find(sku)
	if err != nil {
		return err
	}
	for i := range c.lines {
		if c.lines[i].product.SKU == sku {
			c.lines[i].qty += qty
			return nil
		}
	}
	c.lines = append(c.lines, line{p, qty})
	return nil
}

// Apply sets the coupon of the cart; the last one wins.
func (c *Cart) Apply(code string) error {
	k, err := FindCoupon(code)
	if err != nil {
		return err
	}
	c.coupon = k
	return nil
}

// Subtotal is the price without discounts.
func (c *Cart) Subtotal() int {
	sum := 0
	for _, l := range c.lines {
		sum += l.product.Cents * l.qty
	}
	return sum
}

// Total is what the customer pays.
func (c *Cart) Total() int {
	sum := 0
	for _, l := range c.lines {
		sum += (l.product.Cents - c.coupon.Off(l.product.Cents)) * l.qty
	}
	return sum
}
