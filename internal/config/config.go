// Package config reads service settings from the environment.
// The Tiltfile sets these from ports.json; the defaults here mirror that file
// so a service can also be started by hand with `go run`.
package config

import "os"

type Config struct {
	Port         string
	OrdersURL    string
	PaymentsURL  string
	InventoryURL string
}

// Load returns the config, using defaultPort when PORT is unset.
func Load(defaultPort string) Config {
	return Config{
		Port:         get("PORT", defaultPort),
		OrdersURL:    get("ORDERS_URL", "http://127.0.0.1:8081"),
		PaymentsURL:  get("PAYMENTS_URL", "http://127.0.0.1:8082"),
		InventoryURL: get("INVENTORY_URL", "http://127.0.0.1:8083"),
	}
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// devloop:touch
