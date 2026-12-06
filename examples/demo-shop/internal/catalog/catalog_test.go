package catalog

import "testing"

func TestFindProduct(t *testing.T) {
	p, ok := Find("coffee")
	if !ok || p.PriceCents != 1299 {
		t.Fatalf("unexpected product: %+v, found=%v", p, ok)
	}
}

func TestUnknownProduct(t *testing.T) {
	if _, ok := Find("missing"); ok {
		t.Fatal("unknown product was found")
	}
}
