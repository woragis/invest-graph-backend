package httpserver

import (
	"net/http"

	"github.com/unipe/invest-graph/backend/server/internal/middleware"
)

// NewHandler mounts routes and wraps them with HTTP middleware.
func NewHandler(app *App, cfg middleware.Config) http.Handler {
	mux := http.NewServeMux()
	Mount(mux, app)
	return middleware.Chain(cfg, mux)
}
