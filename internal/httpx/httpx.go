// Package httpx has small HTTP helpers shared by every service.
package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error writes a JSON error body.
func Error(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// Healthz reports that the process is up and names the service, so a probe can
// tell this process apart from anything else answering on the same port.
func Healthz(service string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": service})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Logging logs one line per request, skipping /healthz to keep probe noise out.
func Logging(service string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %s %d %s", service, r.Method, r.URL.RequestURI(), rec.status, time.Since(start))
		}
	})
}

var client = &http.Client{Timeout: 5 * time.Second}

// StatusError is returned by GetJSON when the upstream answers with a non-200 status.
type StatusError struct {
	URL  string
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("GET %s: status %d", e.URL, e.Code)
}

// GetJSON fetches url and decodes a JSON body into out.
func GetJSON(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &StatusError{URL: url, Code: resp.StatusCode}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Serve registers /healthz, wraps mux with logging, logs a startup line, and listens
// on loopback only. Binding 127.0.0.1 (not ":port") makes a port clash fail with
// "address already in use" instead of silently sharing the port with another
// process, which on macOS can make probes and peers hit the wrong server.
func Serve(service, port, buildTime string, mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", Healthz(service))
	log.Printf("starting service=%s port=%s build=%s", service, port, buildTime)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, Logging(service, mux)))
}
