package handlers

import (
	"PVZService/internal/auth"
	"encoding/json"
	"net/http"
	"strings"
)

type dummyLoginRqst struct {
	Role string `json:"role"`
}

var allowedRoles = map[string]bool{
	"employee":  true,
	"moderator": true,
}

func DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dummyLoginRqst

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Role = strings.TrimSpace(req.Role)
	if !allowedRoles[req.Role] {
		writeError(w, http.StatusBadRequest, "invalid role")
		return
	}

	token, err := auth.GenerateToken(req.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
