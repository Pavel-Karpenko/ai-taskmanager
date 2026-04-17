package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/service"
)

type contextKey string

const claimsKey contextKey = "claims"

func RequireAuth(authSvc *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearer(r)
			if token == "" {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			claims, err := authSvc.ParseToken(token)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromCtx(ctx context.Context) *service.Claims {
	c, _ := ctx.Value(claimsKey).(*service.Claims)
	return c
}

func UserIDFromCtx(ctx context.Context) string {
	if c := ClaimsFromCtx(ctx); c != nil {
		return c.UserID
	}
	return ""
}

func RoleFromCtx(ctx context.Context) domain.Role {
	if c := ClaimsFromCtx(ctx); c != nil {
		return c.Role
	}
	return ""
}

func extractBearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	// Fallback for EventSource (SSE) which cannot send custom headers
	return r.URL.Query().Get("token")
}
