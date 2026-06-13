package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/roman-kulish/chore-bounty/internal/auth"
	"github.com/roman-kulish/chore-bounty/internal/config"
)

// NewRouter builds and returns the application HTTP router.
func NewRouter(cfg *config.Config, db *sql.DB, dataDir string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(jsonContentType)

	// Health check — no auth required.
	r.Get("/health", handleHealth())

	teamDomain := os.Getenv("CF_ACCESS_TEAM_DOMAIN")
	aud := os.Getenv("CF_ACCESS_AUD")
	cfAuth := auth.CloudflareAuth(cfg, teamDomain, aud)

	r.Route("/api", func(r chi.Router) {
		r.Use(cfAuth)

		// Current user
		r.Get("/me", handleMe(cfg))

		// Dashboard blurbs (AI progress cache)
		r.Get("/blurbs", handleGetBlurbs(cfg, db))

		// Weeks
		r.Get("/weeks", handleListWeeks(db))
		r.Get("/weeks/current", handleCurrentWeek(cfg, db))
		r.Get("/weeks/{weekID}", handleGetWeek(cfg, db))

		// Task completions
		r.Post("/weeks/{weekID}/tasks/{taskID}/completions/{day}", handleAddCompletion(cfg, db))
		r.Delete("/weeks/{weekID}/tasks/{taskID}/completions/{day}", handleRemoveCompletion(cfg, db))

		// Custom tasks
		r.Post("/weeks/{weekID}/tasks", handleAddTask(cfg, db))

		// Wishlist
		r.Get("/wishlist", handleListWishlist(cfg, db))
		r.Post("/wishlist", handleAddWishlistItem(cfg, db))
		r.Delete("/wishlist/{itemID}", handleRemoveWishlistItem(cfg, db))

		// Parent-only routes
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireParent)

			r.Post("/weeks/{weekID}/close", handleCloseWeek(cfg, db, dataDir))
			r.Put("/weeks/{weekID}/awards/{childID}", handleSetAward(cfg, db))
			// Parent override: remove any completion for any child
			r.Delete("/weeks/{weekID}/tasks/{taskID}/completions/{childID}/{day}", handleAdminRemoveCompletion(db))
		})
	})

	// Static files — serve embedded frontend build.
	// TODO (Phase 1): Embed frontend/dist using go:embed.
	// For now, serve from filesystem for development convenience.
	staticDir := "./frontend/dist"
	r.Handle("/*", http.FileServer(http.Dir(staticDir)))

	return r
}

// jsonContentType sets the Content-Type header for all API responses.
func jsonContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 4 && r.URL.Path[:5] == "/api/" ||
			r.URL.Path == "/api" || r.URL.Path == "/health" {
			w.Header().Set("Content-Type", "application/json")
		}
		next.ServeHTTP(w, r)
	})
}

// writeJSON encodes v as JSON and writes it as a { "data": v } envelope.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"data": v})
}

// writeError writes a { "error": msg } JSON response.
func writeError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
