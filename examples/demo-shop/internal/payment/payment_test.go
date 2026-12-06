package payment

import "testing"

func TestAuthorize(t *testing.T) {
	got, e := Authorize("demo-1", 1000)
	if e != nil || got.AmountCents != 1000 {
		t.Fatalf("%+v %v", got, e)
	}
}
func TestEmptyReference(t *testing.T) {
	if _, e := Authorize("", 100); e == nil {
		t.Fatal("expected error")
	}
}
func TestZeroAmount(t *testing.T) {
	if _, e := Authorize("x", 0); e == nil {
		t.Fatal("expected error")
	}
}
func TestNegativeAmount(t *testing.T) {
	if _, e := Authorize("x", -1); e == nil {
		t.Fatal("expected error")
	}
}
