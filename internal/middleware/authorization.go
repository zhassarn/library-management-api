package middleware

import (
	"net/http"
	"slices"

	"library-management-api/internal/response"
)

func RequireRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "TOKEN_MISSING", "Авторизация токені жоқ")
				return
			}
			if !slices.Contains(roles, claims.Role) {
				response.Error(w, http.StatusForbidden, "FORBIDDEN", "Бұл әрекетке рұқсат жоқ: "+claims.Role+" рөлі жеткіліксіз")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
