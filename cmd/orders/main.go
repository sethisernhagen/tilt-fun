// Command orders returns fake orders priced via the payments service.
package main

import (
	"fmt"
	"net/http"

	"example.com/devloop/internal/config"
	"example.com/devloop/internal/httpx"
	"example.com/devloop/internal/pricing"
	"example.com/devloop/internal/version"
)

const service = "orders"

type line struct {
	SKU       string `json:"sku"`
	Qty       int    `json:"qty"`
	UnitCents int    `json:"unit_cents"`
}

var orders = map[string][]line{
	"1001": {{"widget", 2, 1250}, {"gadget", 1, 4999}},
	"1002": {{"sprocket", 10, 199}},
}

func main() {
	cfg := config.Load("8081")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		lines, ok := orders[id]
		if !ok {
			httpx.Error(w, http.StatusNotFound, "order not found")
			return
		}
		subtotal := 0
		for _, l := range lines {
			subtotal += pricing.LineTotal(l.UnitCents, l.Qty)
		}
		var quote map[string]any
		url := fmt.Sprintf("%s/quote?amount=%d", cfg.PaymentsURL, subtotal)
		if err := httpx.GetJSON(r.Context(), url, &quote); err != nil {
			httpx.Error(w, http.StatusBadGateway, "payments: "+err.Error())
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"service": service,
			"id":      id,
			"lines":   lines,
			"payment": quote,
		})
	})
	httpx.Serve(service, cfg.Port, version.BuildTime, mux)
}
