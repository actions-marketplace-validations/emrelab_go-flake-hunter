package cart

import "testing"

func TestSingleItem(t *testing.T) {
	got, err := Subtotal([]Item{{"coffee", 2}})
	if err != nil || got != 2598 {
		t.Fatalf("got %d: %v", got, err)
	}
}
func TestMultipleItems(t *testing.T) {
	got, err := Subtotal([]Item{{"coffee", 1}, {"mug", 1}})
	if err != nil || got != 3198 {
		t.Fatalf("got %d: %v", got, err)
	}
}
func TestEmptyCart(t *testing.T) {
	if _, err := Subtotal(nil); err == nil {
		t.Fatal("expected error")
	}
}
func TestUnknownProduct(t *testing.T) {
	if _, err := Subtotal([]Item{{"missing", 1}}); err == nil {
		t.Fatal("expected error")
	}
}
func TestInsufficientStock(t *testing.T) {
	if _, err := Subtotal([]Item{{"mug", 100}}); err == nil {
		t.Fatal("expected error")
	}
}
