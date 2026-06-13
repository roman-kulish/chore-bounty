package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/roman-kulish/chore-bounty/internal/config"
)

type contextKey string

// UserContextKey is the key used to store the authenticated user in the request context.
const UserContextKey contextKey = "user"

// User represents an authenticated user extracted from the CF Access JWT.
type User struct {
	Email string
	Name  string
	Role  string // "parent" | "child"
	ID    string // child.id or parent email
}

// cfAccessClaims represents the JWT claims issued by Cloudflare Access.
type cfAccessClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// cfCertsResponse is the JWKS response from the CF Access certs endpoint.
type cfCertsResponse struct {
	Keys []json.RawMessage `json:"keys"`
}

// CloudflareAuth returns middleware that verifies Cloudflare Access JWTs and
// injects the resolved User into the request context.
//
// Development mode: when aud is empty, the middleware accepts an X-Debug-Email
// header to bypass CF Access auth. Never deploy with an empty aud.
func CloudflareAuth(cfg *config.Config, teamDomain, aud string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Development bypass — no CF Access AUD configured.
			if aud == "" {
				debugEmail := r.Header.Get("X-Debug-Email")
				if debugEmail != "" {
					user, ok := resolveUser(cfg, debugEmail)
					if !ok {
						http.Error(w, `{"error":"user not configured"}`, http.StatusForbidden)
						return
					}
					next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
					return
				}
				http.Error(w, `{"error":"missing X-Debug-Email in dev mode"}`, http.StatusUnauthorized)
				return
			}

			token := r.Header.Get("Cf-Access-Jwt-Assertion")
			if token == "" {
				http.Error(w, `{"error":"missing CF Access token"}`, http.StatusUnauthorized)
				return
			}

			email, err := verifyCFToken(token, teamDomain, aud)
			if err != nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}

			user, ok := resolveUser(cfg, email)
			if !ok {
				http.Error(w, `{"error":"user not configured"}`, http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
		})
	}
}

// RequireParent is middleware that rejects requests from non-parent users.
func RequireParent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := GetUser(r.Context())
		if !ok || user.Role != "parent" {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetUser extracts the authenticated User from a request context.
func GetUser(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(UserContextKey).(*User)
	return u, ok
}

func withUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, UserContextKey, u)
}

func resolveUser(cfg *config.Config, email string) (*User, bool) {
	role, id, name, found := cfg.LookupByEmail(email)
	if !found {
		return nil, false
	}
	return &User{Email: email, Name: name, Role: role, ID: id}, true
}

// verifyCFToken verifies a Cloudflare Access JWT using the team's public keys.
//
// TODO (Phase 1): Implement full JWKS key fetching and rotation caching.
// The current implementation parses without signature verification and is
// suitable only for the initial scaffold. Replace before deploying.
func verifyCFToken(token, teamDomain, aud string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid token format")
	}

	// TODO: fetch JWKS from https://{teamDomain}/cdn-cgi/access/certs,
	// cache keys in memory with TTL, and use jwt.NewParser with a proper
	// key function that selects the key by kid claim.
	_ = teamDomain
	_ = aud

	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &cfAccessClaims{}
	if _, _, err := parser.ParseUnverified(token, claims); err != nil {
		return "", fmt.Errorf("parsing token: %w", err)
	}
	if claims.Email == "" {
		return "", fmt.Errorf("no email in token claims")
	}
	return claims.Email, nil
}
