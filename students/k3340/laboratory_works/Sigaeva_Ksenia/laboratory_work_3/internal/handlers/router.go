package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	auth := &authHandler{db: pool}
	a := &api{db: pool, auth: auth}
	mux.HandleFunc("POST /api/auth/register", auth.register)
	mux.HandleFunc("POST /api/auth/login", auth.login)
	mux.HandleFunc("POST /api/auth/logout", auth.logout)
	mux.HandleFunc("GET /api/auth/me", auth.me)
	mux.HandleFunc("PATCH /api/auth/me", auth.updateMe)
	mux.HandleFunc("POST /api/auth/password", auth.changePassword)
	mux.HandleFunc("GET /api/analytics/{name}", a.analytics)
	mux.HandleFunc("GET /api/reports/distribution", a.report)
	mux.HandleFunc("POST /api/print-runs/{id}/complete", a.completeRun)
	mux.HandleFunc("POST /api/allocations/{id}/dispatch", a.dispatch)
	mux.HandleFunc("POST /api/printing-houses/{id}/close", a.closeHouse)
	mux.HandleFunc("GET /api/printing-houses/{id}/closure-plan", a.closurePlan)
	mux.HandleFunc("GET /api/newspapers/{id}/certificate", a.certificate)
	mux.HandleFunc("GET /api/newspapers/{id}/printing-houses", a.newspaperHouses)
	mux.HandleFunc("GET /api/printing-houses/{id}/details", a.houseDetail)
	mux.HandleFunc("GET /api/{resource}", a.collection)
	mux.HandleFunc("POST /api/{resource}", a.collection)
	mux.HandleFunc("GET /api/{resource}/{id}", a.item)
	mux.HandleFunc("PATCH /api/{resource}/{id}", a.item)
	mux.HandleFunc("DELETE /api/{resource}/{id}", a.item)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(struct {
				Error string `json:"error"`
			}{Error: "database unavailable"})
			return
		}
		health(w)
	})
	return withCORS(mux)
}

func health(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(struct {
		Status string `json:"status"`
	}{Status: "ok"})
}
