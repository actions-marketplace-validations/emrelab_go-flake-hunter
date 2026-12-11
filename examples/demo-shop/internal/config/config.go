package config

import "os"

func ShippingRegion() string {
	if os.Getenv("DEMO_SHIPPING_REGION") == "remote" {
		return "remote"
	}
	return "local"
}
