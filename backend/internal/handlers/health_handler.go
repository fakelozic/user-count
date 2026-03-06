package handlers

import (
	"net/http"

	"github.com/fakelozic/user-count/internal/utils"
)

func HealthHandler(w http.ResponseWriter, _ *http.Request) {
	utils.ResponseWithJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{Message: "OK"})
}
