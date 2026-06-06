package httpserver

import "net/http"

// NewHandler mounts routes on a ServeMux (S1 skeleton — middleware added in S12).
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	return mux
}
