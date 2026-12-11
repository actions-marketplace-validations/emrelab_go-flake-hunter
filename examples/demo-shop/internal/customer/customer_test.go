package customer

import "testing"

func TestValidLocal(t *testing.T) {
	if !(Customer{"a@example.com", "local"}).Valid() {
		t.Fatal("invalid")
	}
}
func TestValidRemote(t *testing.T) {
	if !(Customer{"a@example.com", "remote"}).Valid() {
		t.Fatal("invalid")
	}
}
func TestMissingEmail(t *testing.T) {
	if (Customer{"", "local"}).Valid() {
		t.Fatal("valid")
	}
}
func TestInvalidRegion(t *testing.T) {
	if (Customer{"a@example.com", "mars"}).Valid() {
		t.Fatal("valid")
	}
}
