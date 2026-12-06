package checkout

import "testing"

// Intentionally order-dependent: another test can leave a promotion enabled.
func TestCheckoutUsesRegularPrice(t *testing.T) {
	got, err := Total(1000, 2)
	if err != nil || got != 2000 {
		t.Fatalf("regular checkout = %d, %v; want 2000", got, err)
	}
}

// Intentionally leaks a shared setting rather than restoring it.
func TestEnablePromotion(t *testing.T) {
	SetPromotion(25)
	got, err := Total(1000, 2)
	if err != nil || got != 1500 {
		t.Fatalf("promotion checkout = %d, %v; want 1500", got, err)
	}
}

func TestRejectInvalidQuantity(t *testing.T) {
	if _, err := Total(1000, 0); err == nil {
		t.Fatal("expected invalid quantity error")
	}
}
