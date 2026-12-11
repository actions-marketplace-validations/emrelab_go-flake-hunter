package coupon

import "testing"

func TestWelcome(t *testing.T) {
	if got := Discount("WELCOME10", 2000); got != 200 {
		t.Fatal(got)
	}
}
func TestCaseInsensitive(t *testing.T) {
	if got := Discount(" welcome10 ", 1000); got != 100 {
		t.Fatal(got)
	}
}
func TestSave5Threshold(t *testing.T) {
	if got := Discount("SAVE5", 1999); got != 0 {
		t.Fatal(got)
	}
}
func TestSave5(t *testing.T) {
	if got := Discount("SAVE5", 2000); got != 500 {
		t.Fatal(got)
	}
}
func TestUnknown(t *testing.T) {
	if got := Discount("unknown", 2000); got != 0 {
		t.Fatal(got)
	}
}
func TestNegative(t *testing.T) {
	if got := Discount("WELCOME10", -10); got != 0 {
		t.Fatal(got)
	}
}
