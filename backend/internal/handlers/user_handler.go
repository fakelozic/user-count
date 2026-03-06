package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/fakelozic/user-count/internal/database/sqlc"
	"github.com/fakelozic/user-count/internal/utils"
)

func (dbApi *DatabaseApi) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var cred struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
		utils.ResponseWithError(w, http.StatusBadRequest, "Bad request here")
		return
	}

	username := strings.TrimSpace(cred.Username)
	password := strings.TrimSpace(cred.Password)

	fmt.Println(username, password)

	if username == "" || password == "" {
		utils.ResponseWithError(w, 400, "please fill all the provided fields")
		return
	}

	user, err := dbApi.DB.GetUserByUsername(r.Context(), username)

	if err != nil {
		utils.ResponseWithError(w, 400, fmt.Sprintf("error finding user: %v", err))
		return
	}

	if !utils.CheckPassword(password, user.Password) {
		utils.ResponseWithError(w, http.StatusUnauthorized, "Wrong password")
		return
	}

	tokenString, err := utils.CreateToken(user)
	if err != nil {
		utils.ResponseWithError(w, http.StatusInternalServerError, "Internal error")
	}

	cookie := http.Cookie{
		Name:     "jwt_token",
		Value:    tokenString,
		Expires:  time.Now().Add(24 * time.Hour), // Matches token expiry
		HttpOnly: true,                           // 🔒 CRITICAL: JS cannot read this
		Secure:   false,                          // Set to TRUE when using HTTPS (Production)
		Path:     "/",                            // Cookie works on all pages
		SameSite: http.SameSiteLaxMode,           // Prevents CSRF attacks
	}

	http.SetCookie(w, &cookie)

	utils.ResponseWithJSON(w, http.StatusOK, map[string]string{
		"message": "Login successful",
	})
}

func (dbApi *DatabaseApi) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ResponseWithError(w, http.StatusBadRequest, "Bad JSON format")
		return
	}

	if len(req.Password) < 8 {
		utils.ResponseWithError(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}
	fmt.Println(req.Username, req.Password)
	hashedPass, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.ResponseWithError(w, http.StatusInternalServerError, "Sever failed to hash password")
		return
	}

	user, err := dbApi.DB.CreateUser(r.Context(), sqlc.CreateUserParams{
		Username: req.Username,
		Password: hashedPass,
	})

	if err != nil {
		// In a real app, check specifically for Postgres Error Code 23505 (Unique Violation)
		// For now, we assume any error here is likely a duplicate username.
		http.Error(w, "Username likely already taken", http.StatusConflict)
		return
	}

	user.Username = req.Username

	utils.ResponseWithJSON(w, http.StatusCreated, user)
}

func (dbApi *DatabaseApi) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "jwt_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		MaxAge:   -1,
	})
	utils.ResponseWithJSON(w, http.StatusOK, "Logged out")
}
