package tax

import "fmt"

func Calculate(cents int, region string) (int, error) {
	if cents < 0 {
		return 0, fmt.Errorf("invalid amount")
	}
	switch region {
	case "local":
		return cents * 8 / 100, nil
	case "remote":
		return cents * 5 / 100, nil
	default:
		return 0, fmt.Errorf("unknown region")
	}
}
