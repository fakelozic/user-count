package middlewares

import (
	"context"
	"errors"
	"net/http"

	"github.com/fakelozic/user-count/internal/models"
	"github.com/fakelozic/user-count/internal/utils"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("jwt_token")
		if err != nil {
			if err == http.ErrNoCookie {
				utils.ResponseWithError(w, http.StatusUnauthorized, "No token cookie found")
				return
			}
			utils.ResponseWithError(w, http.StatusBadRequest, "Bad request")
			return
		}
		tokenString := cookie.Value
		claims := &models.Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return utils.SecretKey, nil
		})

		if err != nil || !token.Valid {
			utils.ResponseWithError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		ctx := context.WithValue(r.Context(), utils.UserIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
