package inventory

import "testing"

func TestCoffeeAvailable(t *testing.T) {
	if !Available("coffee", 2) {
		t.Fatal("coffee unavailable")
	}
}
func TestOutOfStock(t *testing.T) {
	if Available("mug", 9) {
		t.Fatal("oversold")
	}
}
func TestUnknownProduct(t *testing.T) {
	if Available("unknown", 1) {
		t.Fatal("unknown product")
	}
}
func TestZeroQuantity(t *testing.T) {
	if Check("coffee", 0) == nil {
		t.Fatal("expected error")
	}
}
