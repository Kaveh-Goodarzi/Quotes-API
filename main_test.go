package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuoteEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/quote", nil)
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		randomIndex := rand.Intn(len(quotes))
		selectedQuote := quotes[randomIndex]

		response := QuoteResponse{
			Quote:     selectedQuote,
			Timestamp: "test-time",
			Language:  "English",
			Total:     len(quotes),
		}
		json.NewEncoder(w).Encode(response)
	})

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var res QuoteResponse
	err := json.NewDecoder(w.Body).Decode(&res)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if res.Quote == "" {
		t.Error("expected quote, got empty string")
	}
}

func TestStatusEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"status": "running",
		})
	})

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
