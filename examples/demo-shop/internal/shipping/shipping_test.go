package shipping

import "testing"

func TestLocalShipping(t *testing.T) {
	got, e := Cost("local", 1000)
	if e != nil || got != 499 {
		t.Fatalf("got %d %v", got, e)
	}
}
func TestFreeShipping(t *testing.T) {
	got, e := Cost("local", 5000)
	if e != nil || got != 0 {
		t.Fatalf("got %d %v", got, e)
	}
}
func TestRemoteShipping(t *testing.T) {
	got, e := Cost("remote", 5000)
	if e != nil || got != 1299 {
		t.Fatalf("got %d %v", got, e)
	}
}
func TestInvalidRegion(t *testing.T) {
	if _, e := Cost("mars", 1000); e == nil {
		t.Fatal("expected error")
	}
}
func TestNegativeSubtotal(t *testing.T) {
	if _, e := Cost("local", -1); e == nil {
		t.Fatal("expected error")
	}
}
