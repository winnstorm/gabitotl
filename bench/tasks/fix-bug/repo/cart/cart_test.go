package cart

import "testing"

func TestTotalWithoutCoupon(t *testing.T) {
	var c Cart
	if err := c.Add("NB-1", 2); err != nil {
		t.Fatal(err)
	}
	if err := c.Add("PN-1", 1); err != nil {
		t.Fatal(err)
	}
	if got := c.Total(); got != 791 {
		t.Errorf("total = %d, want 791", got)
	}
}

func TestUnknownCoupon(t *testing.T) {
	var c Cart
	if c.Apply("NOPE") == nil {
		t.Error("an unknown coupon was accepted")
	}
}
