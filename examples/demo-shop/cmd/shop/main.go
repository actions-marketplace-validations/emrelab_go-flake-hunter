package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"example.com/flake-demo-shop/internal/cart"
	"example.com/flake-demo-shop/internal/catalog"
	"example.com/flake-demo-shop/internal/checkout"
	"example.com/flake-demo-shop/internal/config"
	"example.com/flake-demo-shop/internal/orders"
	"example.com/flake-demo-shop/internal/session"
)

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	mux.HandleFunc("/products", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(catalog.Products())
	})
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		quantity, err := strconv.Atoi(r.URL.Query().Get("quantity"))
		if err != nil {
			http.Error(w, "invalid quantity", http.StatusBadRequest)
			return
		}
		region := r.URL.Query().Get("region")
		if region == "" {
			region = "local"
		}
		quote, err := orders.Calculate([]cart.Item{{ProductID: r.URL.Query().Get("product"), Quantity: quantity}}, region, r.URL.Query().Get("coupon"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(quote)
	})
	mux.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
		p, ok := catalog.Find(r.URL.Query().Get("product"))
		if !ok {
			http.Error(w, "unknown product", http.StatusBadRequest)
			return
		}
		quantity, err := strconv.Atoi(r.URL.Query().Get("quantity"))
		if err != nil {
			http.Error(w, "invalid quantity", http.StatusBadRequest)
			return
		}
		total, err := checkout.Total(p.PriceCents, quantity)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"product": p.ID, "quantity": quantity, "total_cents": total, "shipping_region": config.ShippingRegion(), "session": session.NewID()})
	})
	return mux
}

func main() {
	log.Println("demo shop listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", handler()))
}
