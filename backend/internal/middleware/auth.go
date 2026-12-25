package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
)

type contextKey string

const userIDContextKey contextKey = "id_users"

// TokenVerifier validates a raw JWT access token and returns the authenticated id_users.
type TokenVerifier interface {
	VerifyAccessToken(tokenString string) (uint64, error)
}

// WithUserID attaches id_users to ctx.
func WithUserID(ctx context.Context, idUsers uint64) context.Context {
	return context.WithValue(ctx, userIDContextKey, idUsers)
}

// UserIDFromContext extracts the authenticated id_users from ctx.
func UserIDFromContext(ctx context.Context) (uint64, bool) {
	id, ok := ctx.Value(userIDContextKey).(uint64)
	if !ok || id == 0 {
		return 0, false
	}
	return id, true
}

// RequireAuth protects an httprouter.Handle by validating the Bearer JWT and injecting id_users into r.Context().
func RequireAuth(verifier TokenVerifier) func(httprouter.Handle) httprouter.Handle {
	return func(next httprouter.Handle) httprouter.Handle {
		return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
			tokenString, ok := extractBearerToken(r.Header.Get("Authorization"))
			if !ok {
				writeUnauthorized(w, "Token autentikasi wajib disertakan.")
				return
			}

			idUsers, err := verifier.VerifyAccessToken(tokenString)
			if err != nil || idUsers == 0 {
				writeUnauthorized(w, "Token tidak valid atau sudah kedaluwarsa.")
				return
			}

			ctx := WithUserID(r.Context(), idUsers)
			next(w, r.WithContext(ctx), ps)
		}
	}
}

func extractBearerToken(authHeader string) (string, bool) {
	parts := strings.Fields(strings.TrimSpace(authHeader))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	if parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":    http.StatusUnauthorized,
		"status":  "error",
		"message": message,
		"data":    nil,
	})
}
