package customer

import "strings"

type Customer struct {
	Email  string
	Region string
}

func (c Customer) Valid() bool {
	return strings.Contains(c.Email, "@") && (c.Region == "local" || c.Region == "remote")
}
