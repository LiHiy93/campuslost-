package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"campuslost/internal/service"
)

type Handlers struct {
	User  *UserHandler
	Item  *ItemHandler
	Match *MatchHandler
	Claim *ClaimHandler
}

func NewRouter(h Handlers, userSvc *service.UserService, debugMode bool) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(AuthMiddleware(userSvc, debugMode))

		r.Get("/me", h.User.GetMe)

		r.Get("/items", h.Item.List)
		r.Post("/items", h.Item.Create)
		r.Get("/items/{id}", h.Item.GetByID)
		r.Get("/my/items", h.Item.GetMine)
		r.Patch("/items/{id}/status", h.Item.UpdateStatus)

		r.Get("/my/matches", h.Match.GetMine)
		r.Get("/matches/{id}", h.Match.GetByID)

		r.Post("/matches/{id}/claim", h.Claim.Create)
		r.Get("/my/claims", h.Claim.GetMine)
		r.Patch("/claims/{id}/status", h.Claim.UpdateStatus)
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Debug-Telegram-Id, X-Telegram-Init-Data")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
