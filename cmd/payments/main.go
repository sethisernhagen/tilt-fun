// Command payments returns price quotes using the shared pricing package.
package main

import (
	"net/http"
	"strconv"

	"example.com/devloop/internal/config"
	"example.com/devloop/internal/httpx"
	"example.com/devloop/internal/pricing"
	"example.com/devloop/internal/version"
)

const service = "payments"

func main() {
	cfg := config.Load("8082")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /quote", func(w http.ResponseWriter, r *http.Request) {
		amount, err := strconv.Atoi(r.URL.Query().Get("amount"))
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "amount must be an integer number of cents")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"service": service,
			"quote":   pricing.QuoteFor(amount),
		})
	})
	httpx.Serve(service, cfg.Port, version.BuildTime, mux)
}
