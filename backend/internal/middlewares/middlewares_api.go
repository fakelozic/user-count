package middlewares

import "github.com/fakelozic/user-count/internal/database/sqlc"

type DatabaseApi struct {
	DB *sqlc.Queries
}
