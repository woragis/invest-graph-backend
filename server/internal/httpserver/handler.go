package httpserver

import "net/http"

// NewHandler mounts routes on a ServeMux.
func NewHandler(app *App) http.Handler {
	mux := http.NewServeMux()
	Mount(mux, app)
	return mux
}
