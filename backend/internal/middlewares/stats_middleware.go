package middlewares

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"

	"github.com/fakelozic/user-count/internal/database/sqlc"
	"github.com/fakelozic/user-count/internal/utils"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (dbApi *DatabaseApi) StatsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := r.Context().Value(utils.UserIDKey).(uuid.UUID)

		if !ok {
			utils.ResponseWithError(w, http.StatusInternalServerError, "Stats requires Authentication")
			return
		}

		path := chi.RouteContext(r.Context()).RoutePattern()

		hash := sha256.Sum256([]byte(path))
		urlHashString := hex.EncodeToString(hash[:])

		urlID, err := dbApi.DB.UpsertURL(r.Context(), sqlc.UpsertURLParams{
			UrlHash:     urlHashString,
			OriginalUrl: path,
		})
		if err != nil {
			log.Println("Stats Error (Upsert):", err)
			// Don't break the request just because logging failed!
			next.ServeHTTP(w, r)
			return
		}

		err = dbApi.DB.CreateVisit(r.Context(), sqlc.CreateVisitParams{
			UrlID:  urlID,
			UserID: userID,
		})

		next.ServeHTTP(w, r)
	})
}
