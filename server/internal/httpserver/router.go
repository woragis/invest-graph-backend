package httpserver

import "net/http"

// Mount registers HTTP routes on mux.
func Mount(mux *http.ServeMux, app *App) {
	mux.HandleFunc("GET /health", handleHealth)
	if app != nil && app.DB != nil {
		mux.HandleFunc("GET /ready", handleReady(app.DB, app.Redis))
	}
	if app != nil && app.Assets != nil {
		ah := newAssetHandler(app.Assets)
		mux.HandleFunc("GET /v1/assets", ah.list)
		mux.HandleFunc("GET /v1/assets/{ticker}", ah.getByTicker)
		mux.HandleFunc("POST /v1/assets", ah.create)
	}
}
