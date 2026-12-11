package orders

import (
	"example.com/flake-demo-shop/internal/cart"
	"example.com/flake-demo-shop/internal/coupon"
	"example.com/flake-demo-shop/internal/shipping"
	"example.com/flake-demo-shop/internal/tax"
)

type Quote struct {
	Subtotal int `json:"subtotal_cents"`
	Discount int `json:"discount_cents"`
	Tax      int `json:"tax_cents"`
	Shipping int `json:"shipping_cents"`
	Total    int `json:"total_cents"`
}

func Calculate(items []cart.Item, region, code string) (Quote, error) {
	subtotal, err := cart.Subtotal(items)
	if err != nil {
		return Quote{}, err
	}
	discount := coupon.Discount(code, subtotal)
	taxAmount, err := tax.Calculate(subtotal-discount, region)
	if err != nil {
		return Quote{}, err
	}
	shippingCost, err := shipping.Cost(region, subtotal-discount)
	if err != nil {
		return Quote{}, err
	}
	return Quote{subtotal, discount, taxAmount, shippingCost, subtotal - discount + taxAmount + shippingCost}, nil
}
