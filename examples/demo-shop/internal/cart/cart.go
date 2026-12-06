package cart

import (
	"example.com/flake-demo-shop/internal/catalog"
	"example.com/flake-demo-shop/internal/inventory"
	"fmt"
)

type Item struct {
	ProductID string
	Quantity  int
}

func Subtotal(items []Item) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("cart is empty")
	}
	total := 0
	for _, item := range items {
		p, ok := catalog.Find(item.ProductID)
		if !ok {
			return 0, fmt.Errorf("unknown product: %s", item.ProductID)
		}
		if err := inventory.Check(item.ProductID, item.Quantity); err != nil {
			return 0, err
		}
		total += p.PriceCents * item.Quantity
	}
	return total, nil
}
