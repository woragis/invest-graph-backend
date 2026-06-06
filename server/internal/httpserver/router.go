package httpserver

import "net/http"

// Mount registers HTTP routes on mux.
func Mount(mux *http.ServeMux, app *App) {
	mux.HandleFunc("GET /health", handleHealth)
	if app != nil && app.DB != nil {
		mux.HandleFunc("GET /ready", handleReady(app.DB, app.Redis))
	}
}
