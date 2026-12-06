package tax

import "testing"

func TestLocalRate(t *testing.T) {
	got, e := Calculate(1000, "local")
	if e != nil || got != 80 {
		t.Fatalf("%d %v", got, e)
	}
}
func TestRemoteRate(t *testing.T) {
	got, e := Calculate(1000, "remote")
	if e != nil || got != 50 {
		t.Fatalf("%d %v", got, e)
	}
}
func TestRounding(t *testing.T) {
	got, e := Calculate(99, "local")
	if e != nil || got != 7 {
		t.Fatalf("%d %v", got, e)
	}
}
func TestInvalidRegion(t *testing.T) {
	if _, e := Calculate(100, "x"); e == nil {
		t.Fatal("expected error")
	}
}
func TestNegativeAmount(t *testing.T) {
	if _, e := Calculate(-1, "local"); e == nil {
		t.Fatal("expected error")
	}
}
