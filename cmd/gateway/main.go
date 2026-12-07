// Command gateway is the public entry point. It forwards to orders and inventory.
package main

import (
	"errors"
	"net/http"
	"net/url"

	"example.com/devloop/internal/config"
	"example.com/devloop/internal/httpx"
	"example.com/devloop/internal/version"
)

const service = "gateway"

func main() {
	cfg := config.Load("8080")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", forward(cfg.OrdersURL+"/orders/", "id"))
	mux.HandleFunc("GET /inventory/{sku}", forward(cfg.InventoryURL+"/inventory/", "sku"))
	httpx.Serve(service, cfg.Port, version.BuildTime, mux)
}

// forward calls base+{param} and wraps the upstream JSON in a gateway envelope.
// An upstream 4xx (such as an unknown order) is passed through; anything else is a 502.
func forward(base, param string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := httpx.GetJSON(r.Context(), base+url.PathEscape(r.PathValue(param)), &body); err != nil {
			status := http.StatusBadGateway
			var se *httpx.StatusError
			if errors.As(err, &se) && se.Code >= 400 && se.Code < 500 {
				status = se.Code
			}
			httpx.Error(w, status, err.Error())
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"service": service, "upstream": body})
	}
}
