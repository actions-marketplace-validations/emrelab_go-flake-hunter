package payment

import "fmt"

type Receipt struct {
	Reference   string `json:"reference"`
	AmountCents int    `json:"amount_cents"`
}

func Authorize(reference string, amount int) (Receipt, error) {
	if reference == "" || amount <= 0 {
		return Receipt{}, fmt.Errorf("invalid payment")
	}
	return Receipt{reference, amount}, nil
}
