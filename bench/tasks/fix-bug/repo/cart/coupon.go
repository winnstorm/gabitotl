package cart

import "fmt"

var coupons = map[string]int{"TEN": 10, "HALF": 50}

// Coupon is a percentage off.
type Coupon struct{ Percent int }

// FindCoupon returns the coupon of a code.
func FindCoupon(code string) (Coupon, error) {
	p, ok := coupons[code]
	if !ok {
		return Coupon{}, fmt.Errorf("cart: unknown coupon %q", code)
	}
	return Coupon{Percent: p}, nil
}

// Off returns the discount for an amount in cents.
func (c Coupon) Off(cents int) int { return cents * c.Percent / 100 }
