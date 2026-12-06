package inventory

import "fmt"

var stock = map[string]int{"coffee": 20, "mug": 8, "filter": 40}

func Available(id string, quantity int) bool {
	return quantity > 0 && stock[id] >= quantity
}
func Check(id string, quantity int) error {
	if !Available(id, quantity) {
		return fmt.Errorf("insufficient stock for %s", id)
	}
	return nil
}
