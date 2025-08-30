package middleware

import (
	"context"
	"net/http"

	jwtauth "github.com/go-chi/jwtauth/v5"
)

func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	tokenAuth := jwtauth.New("HS256", []byte(jwtSecret), nil)
	return func(next http.Handler) http.Handler {
		return jwtauth.Verifier(tokenAuth)(jwtauth.Authenticator(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, claims, err := jwtauth.FromContext(r.Context())
			if err != nil || claims["user_id"] == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), "user_id", int(claims["user_id"].(float64)))
			next.ServeHTTP(w, r.WithContext(ctx))
		})))
	}
}
