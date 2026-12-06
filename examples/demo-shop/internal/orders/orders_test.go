package orders

import (
	"example.com/flake-demo-shop/internal/cart"
	"testing"
)

func TestLocalQuote(t *testing.T) {
	q, e := Calculate([]cart.Item{{ProductID: "coffee", Quantity: 2}}, "local", "")
	if e != nil || q.Total != 3304 {
		t.Fatalf("%+v %v", q, e)
	}
}
func TestDiscountQuote(t *testing.T) {
	q, e := Calculate([]cart.Item{{ProductID: "coffee", Quantity: 2}}, "local", "WELCOME10")
	if e != nil || q.Discount != 259 {
		t.Fatalf("%+v %v", q, e)
	}
}
func TestFreeDelivery(t *testing.T) {
	q, e := Calculate([]cart.Item{{ProductID: "coffee", Quantity: 4}}, "local", "")
	if e != nil || q.Shipping != 0 {
		t.Fatalf("%+v %v", q, e)
	}
}
func TestUnknownProduct(t *testing.T) {
	if _, e := Calculate([]cart.Item{{ProductID: "no", Quantity: 1}}, "local", ""); e == nil {
		t.Fatal("expected error")
	}
}
func TestInvalidRegion(t *testing.T) {
	if _, e := Calculate([]cart.Item{{ProductID: "coffee", Quantity: 1}}, "mars", ""); e == nil {
		t.Fatal("expected error")
	}
}
