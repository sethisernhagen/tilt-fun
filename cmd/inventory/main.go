// Command inventory returns fake stock levels. It must not import pricing.
package main

import (
	"net/http"

	"example.com/devloop/internal/config"
	"example.com/devloop/internal/httpx"
	"example.com/devloop/internal/version"
)

const service = "inventory"

var stock = map[string]int{"widget": 42, "gadget": 7, "sprocket": 0}

func main() {
	cfg := config.Load("8083")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /inventory/{sku}", func(w http.ResponseWriter, r *http.Request) {
		sku := r.PathValue("sku")
		n, ok := stock[sku]
		if !ok {
			httpx.Error(w, http.StatusNotFound, "unknown sku")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"service":  service,
			"sku":      sku,
			"on_hand":  n,
			"in_stock": n > 0,
		})
	})
	httpx.Serve(service, cfg.Port, version.BuildTime, mux)
}

// devloop:touch
