package api

import (
	"database/sql"
	"net/http"

	"github.com/roman-kulish/chore-bounty/internal/auth"
	"github.com/roman-kulish/chore-bounty/internal/config"
)

// handleHealth returns a simple liveness response.
func handleHealth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// handleMe returns the current authenticated user's profile.
func handleMe(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.GetUser(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "not authenticated")
			return
		}

		resp := map[string]any{
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
			"id":    user.ID,
		}

		if child, ok := cfg.ChildByEmail(user.Email); ok {
			resp["color"] = child.Color
			resp["avatar"] = child.Avatar
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

// --- Weeks ---

func handleListWeeks(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): query weeks ordered by start_date DESC
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleCurrentWeek(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): return active week with tasks and completions
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleGetWeek(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): return week by ID with tasks and completions
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

// --- Task completions ---

func handleAddCompletion(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): record a task completion for the current user
		// Validate: week is active, day is not in the future, child owns the action
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleRemoveCompletion(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): remove own completion (child) or any completion (parent)
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleAdminRemoveCompletion(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): parent removes any completion by childID + day
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

// --- Custom tasks ---

func handleAddTask(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 2): add a custom task to the current week
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

// --- Week close (parent only) ---

func handleCloseWeek(cfg *config.Config, db *sql.DB, dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 4): validate awards, generate AI summaries + badges,
		// write earnings_ledger, set week status = closed
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleSetAward(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 4): upsert week_awards record for weekID + childID
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

// --- Wishlist ---

func handleListWishlist(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 5): list active wishlist items grouped by child
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleAddWishlistItem(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 5): insert wishlist item with cooldown_expires_at = now+72h,
		// expires_at = now+10days
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

func handleRemoveWishlistItem(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 5): soft-delete — set removed_at and removed_by
		// Child may only remove their own; parent may remove any
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}

// --- AI blurbs ---

func handleGetBlurbs(cfg *config.Config, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO (Phase 3): return cached progress blurbs for all children + family,
		// regenerating any that are older than config.AI.ProgressBlurbTTLHours
		writeError(w, http.StatusNotImplemented, "not implemented")
	}
}
