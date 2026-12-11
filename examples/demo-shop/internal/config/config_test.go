package config

import "testing"

// Intentionally assumes the developer's environment is always local.
func TestDefaultShippingRegion(t *testing.T) {
	if got := ShippingRegion(); got != "local" {
		t.Fatalf("expected local shipping, got %s", got)
	}
}
