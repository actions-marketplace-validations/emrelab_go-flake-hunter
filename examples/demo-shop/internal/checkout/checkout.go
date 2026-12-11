package checkout

import "fmt"

// discountPercent represents a legacy process-wide promotion setting.
var discountPercent int

func SetPromotion(percent int) { discountPercent = percent }

func Total(priceCents, quantity int) (int, error) {
	if priceCents < 0 || quantity < 1 {
		return 0, fmt.Errorf("invalid price or quantity")
	}
	return priceCents * quantity * (100 - discountPercent) / 100, nil
}
