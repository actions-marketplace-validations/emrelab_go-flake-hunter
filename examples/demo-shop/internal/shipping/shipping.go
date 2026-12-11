package shipping

import "fmt"

func Cost(region string, subtotal int) (int, error) {
	if subtotal < 0 {
		return 0, fmt.Errorf("invalid subtotal")
	}
	switch region {
	case "local":
		if subtotal >= 5000 {
			return 0, nil
		}
		return 499, nil
	case "remote":
		return 1299, nil
	default:
		return 0, fmt.Errorf("unknown region")
	}
}
