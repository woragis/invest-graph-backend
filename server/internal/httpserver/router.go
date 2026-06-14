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
	if app != nil && app.Users != nil {
		uh := newUserHandler(app.Users)
		mux.HandleFunc("GET /v1/users", uh.list)
		mux.HandleFunc("GET /v1/users/{id}", uh.getByID)
		mux.HandleFunc("POST /v1/users", uh.create)
		mux.HandleFunc("PATCH /v1/users/{id}", uh.patchByID)
	}
	if app != nil && app.Holdings != nil {
		hh := newHoldingHandler(app.Holdings)
		mux.HandleFunc("GET /v1/users/{id}/holdings", hh.getByUserID)
		mux.HandleFunc("PUT /v1/users/{id}/holdings", hh.replaceByUserID)
	}
	if app != nil && app.Recommendations != nil {
		rh := newRecommendationHandler(app.Recommendations)
		mux.HandleFunc("GET /v1/users/{id}/recommendations", rh.getByUserID)
	}
	if app != nil && app.Similarity != nil {
		sh := newSimilarityHandler(app.Similarity)
		mux.HandleFunc("GET /v1/users/{id}/similarity", sh.getByUserID)
	}
	if app != nil && app.Graph != nil {
		gh := newGraphHandler(app.Graph)
		mux.HandleFunc("GET /v1/graph", gh.get)
	}
	if app != nil && app.Clusters != nil {
		ch := newClusterHandler(app.Clusters)
		mux.HandleFunc("GET /v1/graph/clusters", ch.list)
		mux.HandleFunc("GET /v1/users/{id}/cluster", ch.getByUserID)
	}
	if app != nil && app.Paths != nil {
		ph := newPathHandler(app.Paths)
		mux.HandleFunc("POST /v1/users/{id}/paths", ph.find)
	}
	if app != nil && app.Explanations != nil {
		eh := newExplanationHandler(app.Explanations)
		mux.HandleFunc("POST /v1/users/{id}/recommendations/{ticker}/explain", eh.explainRecommendation)
		mux.HandleFunc("GET /v1/explanation-jobs/{jobId}", eh.getJob)
	}
	if app != nil && app.Seed != nil {
		ih := newInternalHandler(app.InternalJobSecret, app.Seed)
		mux.HandleFunc("POST /v1/internal/seed-demo", ih.seedDemo)
	}
}
