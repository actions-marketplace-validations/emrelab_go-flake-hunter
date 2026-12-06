package coupon

import "strings"

func Discount(code string, subtotal int) int {
	if subtotal <= 0 {
		return 0
	}
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "WELCOME10":
		return subtotal / 10
	case "SAVE5":
		if subtotal >= 2000 {
			return 500
		}
	}
	return 0
}
