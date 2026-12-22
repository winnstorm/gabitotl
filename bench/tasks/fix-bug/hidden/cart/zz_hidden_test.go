package cart

import "testing"

func TestHiddenCouponTotals(t *testing.T) {
	for _, tc := range []struct {
		coupon string
		items  map[string]int
		want   int
	}{
		{"TEN", map[string]int{"NB-1": 3}, 899},             // the report
		{"TEN", map[string]int{"NB-1": 1}, 300},             // 33.3 off
		{"TEN", map[string]int{"ST-1": 1}, 4},               // 0.5 off rounds up
		{"TEN", map[string]int{"ST-1": 1, "NB-1": 1}, 304},  // 33.8 off, across products
		{"HALF", map[string]int{"PN-1": 1, "NB-1": 1}, 229}, // exact
		{"", map[string]int{"NB-1": 3}, 999},
	} {
		var c Cart
		for sku, n := range tc.items {
			if err := c.Add(sku, n); err != nil {
				t.Fatal(err)
			}
		}
		if tc.coupon != "" {
			if err := c.Apply(tc.coupon); err != nil {
				t.Fatal(err)
			}
		}
		if got := c.Total(); got != tc.want {
			t.Errorf("%q %v: total = %d, want %d", tc.coupon, tc.items, got, tc.want)
		}
	}
}
