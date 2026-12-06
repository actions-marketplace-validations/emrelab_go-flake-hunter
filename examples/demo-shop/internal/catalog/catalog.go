package catalog

// Product prices are expressed in cents to avoid rounding errors.
type Product struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
}

func Products() []Product {
	return []Product{{"coffee", "Coffee beans", 1299}, {"mug", "Travel mug", 1899}, {"filter", "Paper filters", 599}}
}

func Find(id string) (Product, bool) {
	for _, product := range Products() {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}
