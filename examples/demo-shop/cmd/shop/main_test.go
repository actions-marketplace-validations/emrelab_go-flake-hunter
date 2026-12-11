package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/health", nil))
	if r.Code != http.StatusOK || r.Body.String() != "ok\n" {
		t.Fatalf("health: %d %q", r.Code, r.Body.String())
	}
}

func TestProducts(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/products", nil))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "coffee") {
		t.Fatalf("products: %d %q", r.Code, r.Body.String())
	}
}

func TestCheckoutUnknownProduct(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/checkout?product=missing&quantity=1", nil))
	if r.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", r.Code)
	}
}

func TestQuote(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/quote?product=coffee&quantity=2&coupon=WELCOME10", nil))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"discount_cents":259`) {
		t.Fatalf("quote: %d %q", r.Code, r.Body.String())
	}
}
